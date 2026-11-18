// Package access owns request identities. It never changes the global database
// connection or grants permissions from client supplied library/user IDs.
package access

import (
	"cm_collectors_server/core"
	"cm_collectors_server/models"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type Identity struct {
	Enabled            bool     `json:"enabled"`
	Authenticated      bool     `json:"authenticated"`
	Admin              bool     `json:"admin"`
	Guest              bool     `json:"guest"`
	UserID             string   `json:"userId"`
	Username           string   `json:"username"`
	MustChangePassword bool     `json:"mustChangePassword"`
	Libraries          []string `json:"-"`
	SubscriptionID     string   `json:"-"`
	MediaDramaID       string   `json:"-"`
}

// ClientKey identifies the account/mode a browser page was initialized for.
// It is a consistency check only; authentication still comes from the session.
func (i *Identity) ClientKey() string {
	owner := i.UserID
	if owner == "" {
		if i.Guest {
			owner = "guest"
		} else {
			owner = "anonymous"
		}
	}
	return strconv.FormatBool(i.Enabled) + ":" + owner
}

func Get(c *gin.Context) *Identity {
	if v, ok := c.Get("identity"); ok {
		return v.(*Identity)
	}
	return &Identity{}
}
func DB(c *gin.Context) *gorm.DB {
	i := Get(c)
	if (c.Request.Method == "DELETE" || c.Request.Method == "PUT") && !strings.HasPrefix(c.FullPath(), "/api/searchFavorites") && (!i.Enabled || i.Admin) {
		return RootDB(c)
	}
	return models.WithAccessScope(RootDB(c), &models.AccessScope{Restricted: i.SubscriptionID != "" || (i.Enabled && !i.Admin), Libraries: i.Libraries, OwnerID: i.UserID, Personal: i.Enabled || i.UserID != ""})
}
func RootDB(c *gin.Context) *gorm.DB {
	if db, ok := c.Get("accountDB"); ok {
		return db.(*gorm.DB).Session(&gorm.Session{})
	}
	return core.DBS()
}
func Settings(db *gorm.DB) (models.AccountSettings, error) {
	var s models.AccountSettings
	err := db.First(&s, 1).Error
	return s, err
}
func Token() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	return hex.EncodeToString(b), err
}

// TVToken generates an eight-character, cryptographically random subscription key.
func TVToken(db *gorm.DB) (string, error) {
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	for attempt := 0; attempt < 10; attempt++ {
		key := make([]byte, 8)
		for i := range key {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
			if err != nil {
				return "", err
			}
			key[i] = alphabet[n.Int64()]
		}
		var count int64
		if err := db.Model(&models.TVSubscription{}).Where("token_hash = ?", Hash(string(key))).Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			return string(key), nil
		}
	}
	return "", errors.New("生成订阅地址失败，请重试")
}
func TVKey(c *gin.Context) string {
	if c.FullPath() == "/api/tvbox/:tvKey" {
		return c.Param("tvKey")
	}
	return c.Query("tvKey")
}
func Hash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func Password(s string) (string, error) {
	if !utf8.ValidString(s) || utf8.RuneCountInString(s) < 4 || utf8.RuneCountInString(s) > 16 {
		return "", errors.New("密码需为 4–16 个字符")
	}
	b, err := bcrypt.GenerateFromPassword([]byte(s), bcrypt.DefaultCost)
	return string(b), err
}
func ValidUsername(s string) bool {
	n := utf8.RuneCountInString(s)
	return utf8.ValidString(s) && strings.TrimSpace(s) == s && n >= 4 && n <= 16
}
func ValidName(s string) bool { return strings.TrimSpace(s) == s && len(s) > 0 && len(s) <= 80 }
func LibrariesValid(db *gorm.DB, ids []string) bool {
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] || id == "" {
			return false
		}
		seen[id] = true
	}
	var n int64
	return db.Model(&models.FilesBases{}).Where("id IN ?", ids).Count(&n).Error == nil && int(n) == len(ids)
}
func (i *Identity) Allows(id string) bool {
	if i.SubscriptionID == "" && (!i.Enabled || i.Admin) {
		return true
	}
	for _, v := range i.Libraries {
		if v == id && id != "" {
			return true
		}
	}
	return false
}
func (i *Identity) Resource(db *gorm.DB, id string) bool {
	var r models.Resources
	return id != "" && db.Select("id", "filesBases_id").First(&r, "id = ?", id).Error == nil && i.Allows(r.FilesBasesID)
}
func (i *Identity) Drama(db *gorm.DB, id string) bool {
	var d models.ResourcesDramaSeries
	return id != "" && db.Select("id", "resources_id").First(&d, "id = ?", id).Error == nil && i.Resource(db, d.ResourcesID)
}
func Resolve(c *gin.Context, db *gorm.DB, s models.AccountSettings) (*Identity, error) {
	i := &Identity{Enabled: s.Enabled}
	// Default TV access is explicitly public, but remains confined to TV/media read routes.
	if TVKey(c) == "default" || (TVKey(c) == "" && (c.FullPath() == "/api/tvbox/home" || c.FullPath() == "/api/tvbox/sites/videos")) {
		if !core.Config.General.TvBoxEnabled || !s.DefaultTVAllowed() {
			return nil, errors.New("默认 TVBox 地址已停用")
		}
		i.SubscriptionID = "default"
		i.Authenticated = true
		if err := db.Model(&models.FilesBases{}).Pluck("id", &i.Libraries).Error; err != nil {
			return nil, err
		}
		return i, nil
	}
	if key := TVKey(c); key != "" {
		if !core.Config.General.TvBoxEnabled {
			return nil, errors.New("TVBox 已关闭")
		}
		var sub models.TVSubscription
		if db.Where("token_hash = ? AND disabled = ?", Hash(key), false).First(&sub).Error != nil {
			return nil, errors.New("订阅已失效")
		}
		i.SubscriptionID = sub.ID
		i.Libraries = sub.Libraries
		i.Authenticated = true
		return i, nil
	}
	if !s.Enabled {
		i.UserID = s.InitialAdminID
		return i, nil
	}
	token, _ := c.Cookie("cm_session")
	sessionHash := Hash(token)
	if mediaKey := c.Query("mediaKey"); mediaKey != "" {
		var ticket models.AccountMediaTicket
		if db.First(&ticket, "token_hash = ? AND expires_at > ?", Hash(mediaKey), time.Now()).Error != nil {
			return nil, errors.New("播放授权已失效")
		}
		i.MediaDramaID = ticket.DramaSeriesID
		sessionHash = ticket.SessionHash
		token = "media-ticket"
	}
	var session models.AccountSession
	if token == "" || db.First(&session, "token_hash = ? AND revision = ? AND expires_at > ?", sessionHash, s.Revision, time.Now()).Error != nil {
		return i, nil
	}
	if session.Guest {
		if s.GuestEnabled {
			i.Guest = true
			i.Authenticated = true
			i.Libraries = s.GuestLibraries
		}
		return i, nil
	}
	var u models.Account
	if db.First(&u, "id = ? AND disabled = ?", session.UserID, false).Error != nil {
		return i, nil
	}
	i.UserID = u.ID
	i.Username = u.Username
	i.Admin = u.Admin
	i.MustChangePassword = u.MustChangePassword
	i.Authenticated = true
	if !u.Admin {
		var role models.AccountRole
		if db.First(&role, "id = ?", u.RoleID).Error == nil {
			i.Libraries = role.Libraries
		}
	}
	return i, nil
}
func SetSession(c *gin.Context, db *gorm.DB, s models.AccountSettings, u string, guest bool) error {
	token, err := Token()
	if err != nil {
		return err
	}
	session := models.AccountSession{TokenHash: Hash(token), UserID: u, Guest: guest, Revision: s.Revision, ExpiresAt: time.Now().Add(7 * 24 * time.Hour)}
	if err = db.Create(&session).Error; err != nil {
		return err
	}
	c.SetSameSite(http.SameSiteLaxMode)
	// A session cookie is discarded when the browser session ends. The database
	// expiry remains an upper bound; browser session restoration may retain cookies.
	c.SetCookie("cm_session", token, 0, "/", "", c.Request.TLS != nil, true)
	return nil
}
func RedactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "[invalid URL]"
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) == 3 && parts[0] == "api" && parts[1] == "tvbox" && parts[2] != "home" {
		u.Path = "/api/tvbox/[redacted]"
		u.RawPath = ""
	}
	q := u.Query()
	for _, key := range []string{"tvKey", "mediaKey"} {
		if q.Has(key) {
			q.Set(key, "[redacted]")
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}
