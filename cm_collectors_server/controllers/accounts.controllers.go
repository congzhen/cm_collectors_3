package controllers

import (
	"cm_collectors_server/access"
	"cm_collectors_server/core"
	"cm_collectors_server/models"
	"cm_collectors_server/response"
	"errors"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"net/http"
	"sync"
	"time"
)

type Accounts struct{}

func (Accounts) Media(c *gin.Context) {
	i := access.Get(c)
	db := access.RootDB(c)
	id := c.Param("dramaSeriesId")
	if !i.Enabled || !i.Authenticated || !i.Drama(db, id) {
		c.AbortWithStatus(403)
		return
	}
	key, err := access.Token()
	if ResError(c, err) != nil {
		return
	}
	session, _ := c.Cookie("cm_session")
	ticket := models.AccountMediaTicket{TokenHash: access.Hash(key), SessionHash: access.Hash(session), DramaSeriesID: id, ExpiresAt: time.Now().Add(6 * time.Hour)}
	if ResError(c, db.Create(&ticket).Error) != nil {
		return
	}
	db.Where("expires_at <= ?", time.Now()).Delete(&models.AccountMediaTicket{})
	response.OkWithData(key, c)
}

var accountMutation sync.Mutex
var loginAttempts = struct {
	sync.Mutex
	entries map[string][]time.Time
}{entries: map[string][]time.Time{}}

func allowLogin(ip string) bool {
	loginAttempts.Lock()
	defer loginAttempts.Unlock()
	now := time.Now()
	for key, v := range loginAttempts.entries {
		first := 0
		for first < len(v) && now.Sub(v[first]) >= time.Minute {
			first++
		}
		if first == len(v) {
			delete(loginAttempts.entries, key)
		} else {
			loginAttempts.entries[key] = v[first:]
		}
	}
	v := loginAttempts.entries[ip]
	if len(v) >= 12 {
		return false
	}
	loginAttempts.entries[ip] = append(v, now)
	return true
}
func (Accounts) Status(c *gin.Context) {
	s, err := access.Settings(access.RootDB(c))
	if ResError(c, err) != nil {
		return
	}
	theme := ""
	if id := access.Get(c).UserID; id != "" {
		var u models.Account
		if ResError(c, access.RootDB(c).First(&u, "id = ?", id).Error) != nil {
			return
		}
		theme = u.Theme
	}
	response.OkWithData(gin.H{"enabled": s.Enabled, "guestEnabled": s.GuestEnabled, "initialized": s.InitialAdminID != "", "initialAdminId": s.InitialAdminID, "identity": access.Get(c), "theme": theme, "defaultTheme": core.Config.General.Theme}, c)
}

// Theme only writes the request owner's preference, never a client-supplied user ID.
func (Accounts) Theme(c *gin.Context) {
	i := access.Get(c)
	if i.UserID == "" || i.SubscriptionID != "" || (i.Enabled && !i.Authenticated) {
		c.AbortWithStatus(403)
		return
	}
	var in struct {
		Theme string `json:"theme"`
	}
	if c.ShouldBindJSON(&in) != nil || (in.Theme != "bright" && in.Theme != "default") {
		c.AbortWithStatus(400)
		return
	}
	accountMutation.Lock()
	defer accountMutation.Unlock()
	r := access.RootDB(c).Model(&models.Account{}).Where("id = ?", i.UserID).Update("theme", in.Theme)
	if ResError(c, r.Error) != nil {
		return
	}
	if r.RowsAffected == 0 {
		c.AbortWithStatus(404)
		return
	}
	response.OkWithData(in.Theme, c)
}
func (Accounts) Login(c *gin.Context) {
	if !allowLogin(c.ClientIP()) {
		c.AbortWithStatusJSON(429, gin.H{"msg": "尝试次数过多，请稍后重试"})
		return
	}
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Guest    bool   `json:"guest"`
		Theme    string `json:"theme"`
	}
	if c.ShouldBindJSON(&in) != nil {
		c.AbortWithStatus(400)
		return
	}
	if in.Theme != "" && in.Theme != "bright" && in.Theme != "default" {
		c.AbortWithStatus(400)
		return
	}
	// Serialize authentication/session issuance with password resets and mode
	// changes so an in-flight login cannot recreate a revoked session.
	accountMutation.Lock()
	defer accountMutation.Unlock()
	db := access.RootDB(c)
	s, err := access.Settings(db)
	if ResError(c, err) != nil {
		return
	}
	if !s.Enabled {
		c.AbortWithStatus(409)
		return
	}
	var u models.Account
	if in.Guest {
		if !s.GuestEnabled {
			c.AbortWithStatus(403)
			return
		}
	} else {
		if db.First(&u, "username = ? AND disabled = ?", in.Username, false).Error != nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
			c.AbortWithStatusJSON(401, gin.H{"msg": "账号或密码错误"})
			return
		}
	}
	if !in.Guest && in.Theme != "" {
		if ResError(c, db.Model(&u).Update("theme", in.Theme).Error) != nil {
			return
		}
	}
	if ResError(c, access.SetSession(c, db, s, u.ID, in.Guest)) != nil {
		return
	}
	response.OkWithData(true, c)
}
func (Accounts) Logout(c *gin.Context) {
	token, _ := c.Cookie("cm_session")
	if ResError(c, access.RootDB(c).Delete(&models.AccountSession{}, "token_hash = ?", access.Hash(token)).Error) != nil {
		return
	}
	c.SetCookie("cm_session", "", -1, "/", "", c.Request.TLS != nil, true)
	response.OkWithData(true, c)
}
func (Accounts) Password(c *gin.Context) {
	i := access.Get(c)
	if !i.Enabled || i.UserID == "" {
		c.AbortWithStatus(403)
		return
	}
	var in struct {
		Current  string `json:"current"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&in) != nil {
		c.AbortWithStatus(400)
		return
	}
	hash, err := access.Password(in.Password)
	if ResError(c, err) != nil {
		return
	}
	accountMutation.Lock()
	defer accountMutation.Unlock()
	err = access.RootDB(c).Transaction(func(tx *gorm.DB) error {
		var u models.Account
		if err := tx.First(&u, "id = ?", i.UserID).Error; err != nil {
			return err
		}
		if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Current)) != nil {
			return errors.New("原密码不正确")
		}
		if err := tx.Model(&u).Updates(map[string]any{"password_hash": hash, "must_change_password": false}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.AccountSession{}, "user_id = ?", u.ID).Error
	})
	if ResError(c, err) == nil {
		response.OkWithData(true, c)
	}
}
func (Accounts) Management(c *gin.Context) {
	db := access.RootDB(c)
	s, err := access.Settings(db)
	if ResError(c, err) != nil {
		return
	}
	var users []models.Account
	var roles []models.AccountRole
	var subscriptions []models.TVSubscription
	if ResError(c, db.Find(&users).Error) != nil || ResError(c, db.Find(&roles).Error) != nil || ResError(c, db.Find(&subscriptions).Error) != nil {
		return
	}
	response.OkWithData(gin.H{"settings": s, "users": users, "roles": roles, "subscriptions": subscriptions, "serverPort": core.Config.System.Port, "defaultTVEnabled": s.DefaultTVAllowed()}, c)
}
func (Accounts) TVSettings(c *gin.Context) {
	var in struct {
		Enabled *bool `json:"enabled"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Enabled == nil {
		c.AbortWithStatus(400)
		return
	}
	accountMutation.Lock()
	defer accountMutation.Unlock()
	if ResError(c, access.RootDB(c).Model(&models.AccountSettings{}).Where("id = 1").Update("DefaultTVEnabled", *in.Enabled).Error) == nil {
		response.OkWithData(true, c)
	}
}
func (Accounts) Settings(c *gin.Context) {
	var in struct {
		Enabled        bool     `json:"enabled"`
		GuestEnabled   bool     `json:"guestEnabled"`
		GuestLibraries []string `json:"guestLibraries"`
		Username       string   `json:"username"`
		Password       string   `json:"password"`
	}
	if c.ShouldBindJSON(&in) != nil {
		c.AbortWithStatus(400)
		return
	}
	accountMutation.Lock()
	defer accountMutation.Unlock()
	err := access.RootDB(c).Transaction(func(tx *gorm.DB) error {
		s, err := access.Settings(tx)
		if err != nil {
			return err
		}
		if !access.LibrariesValid(tx, in.GuestLibraries) {
			return errors.New("访客文件库无效")
		}
		if s.InitialAdminID == "" && in.Enabled {
			if !access.ValidUsername(in.Username) {
				return errors.New("管理员账号需为 4–16 个字符，且首尾不能含空白")
			}
			hash, err := access.Password(in.Password)
			if err != nil {
				return err
			}
			u := models.Account{ID: core.GenerateUniqueID(), Username: in.Username, PasswordHash: hash, Admin: true}
			if err = tx.Create(&u).Error; err != nil {
				return err
			}
			s.InitialAdminID = u.ID
			// Migrate only personal records. Shared stars and moments are never touched.
			if err = tx.Model(&models.SearchFavorite{}).Where("owner_id = ? OR owner_id IS NULL", "").Update("owner_id", u.ID).Error; err != nil {
				return err
			}
			var rows []models.Resources
			if err = tx.Select("id", "lastPlayTime", "lastPlayFile").Where("lastPlayTime IS NOT NULL").Find(&rows).Error; err != nil {
				return err
			}
			for _, r := range rows {
				p := models.AccountPlayback{UserID: u.ID, ResourceID: r.ID, LastPlayFile: r.LastPlayFile, UpdatedAt: time.Time(*r.LastPlayTime)}
				if err = tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&p).Error; err != nil {
					return err
				}
			}
		}
		if s.Enabled && !in.Enabled && core.Config.General.IsAdminLogin && core.Config.General.AdminPassword == "" {
			return errors.New("请先设置旧模式管理员密码")
		}
		if s.Enabled != in.Enabled {
			s.Revision++
			if err = tx.Where("1 = 1").Delete(&models.AccountSession{}).Error; err != nil {
				return err
			}
			c.SetCookie("adminToken", "", -1, "/", "", c.Request.TLS != nil, true)
		}
		if s.GuestEnabled && !in.GuestEnabled {
			if err = tx.Where("guest = ?", true).Delete(&models.AccountSession{}).Error; err != nil {
				return err
			}
		}
		s.Enabled = in.Enabled
		s.GuestEnabled = in.GuestEnabled
		s.GuestLibraries = in.GuestLibraries
		return tx.Save(&s).Error
	})
	if ResError(c, err) == nil {
		response.OkWithData(true, c)
	}
}
func (Accounts) SaveRole(c *gin.Context) {
	var in models.AccountRole
	if c.ShouldBindJSON(&in) != nil {
		c.AbortWithStatus(400)
		return
	}
	accountMutation.Lock()
	defer accountMutation.Unlock()
	db := access.RootDB(c)
	if !access.ValidName(in.Name) || !access.LibrariesValid(db, in.Libraries) {
		ResError(c, errors.New("角色名称或文件库无效"))
		return
	}
	if in.ID == "" {
		in.ID = core.GenerateUniqueID()
	} else {
		var old models.AccountRole
		if db.First(&old, "id = ?", in.ID).Error != nil {
			c.AbortWithStatus(404)
			return
		}
	}
	if ResError(c, db.Save(&in).Error) == nil {
		response.OkWithData(in, c)
	}
}
func (Accounts) DeleteRole(c *gin.Context) {
	accountMutation.Lock()
	defer accountMutation.Unlock()
	err := access.RootDB(c).Transaction(func(tx *gorm.DB) error {
		var n int64
		if err := tx.Model(&models.Account{}).Where("role_id = ?", c.Param("id")).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return errors.New("请先迁移该角色下的用户")
		}
		return tx.Delete(&models.AccountRole{}, "id = ?", c.Param("id")).Error
	})
	if ResError(c, err) == nil {
		response.OkWithData(true, c)
	}
}
func (Accounts) SaveUser(c *gin.Context) {
	var in struct {
		models.Account
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&in) != nil {
		c.AbortWithStatus(400)
		return
	}
	if !access.ValidUsername(in.Username) {
		ResError(c, errors.New("账号需为 4–16 个字符，且首尾不能含空白"))
		return
	}
	accountMutation.Lock()
	defer accountMutation.Unlock()
	err := access.RootDB(c).Transaction(func(tx *gorm.DB) error {
		s, err := access.Settings(tx)
		if err != nil {
			return err
		}
		if s.InitialAdminID == "" {
			return errors.New("请先初始化管理员")
		}
		if !in.Admin {
			var role models.AccountRole
			if tx.First(&role, "id = ?", in.RoleID).Error != nil {
				return errors.New("请选择有效角色")
			}
		} else {
			in.RoleID = ""
		}
		if in.ID == "" {
			in.ID = core.GenerateUniqueID()
			hash, err := access.Password(in.Password)
			if err != nil {
				return err
			}
			in.PasswordHash = hash
			in.MustChangePassword = true
		} else {
			var old models.Account
			if err = tx.First(&old, "id = ?", in.ID).Error; err != nil {
				return err
			}
			if old.ID == s.InitialAdminID && (!in.Admin || in.Disabled) {
				return errors.New("不能禁用或降级初始管理员")
			}
			if old.Admin && !old.Disabled && (!in.Admin || in.Disabled) {
				var n int64
				tx.Model(&models.Account{}).Where("admin = ? AND disabled = ? AND id <> ?", true, false, old.ID).Count(&n)
				if n == 0 {
					return errors.New("必须保留一个可用管理员")
				}
			}
			in.PasswordHash = old.PasswordHash
			in.Theme = old.Theme
			in.MustChangePassword = old.MustChangePassword
			if in.Password != "" {
				hash, err := access.Password(in.Password)
				if err != nil {
					return err
				}
				in.PasswordHash = hash
				in.MustChangePassword = true
			}
			if err = tx.Delete(&models.AccountSession{}, "user_id = ?", in.ID).Error; err != nil {
				return err
			}
		}
		return tx.Save(&in.Account).Error
	})
	if ResError(c, err) == nil {
		response.OkWithData(in.Account, c)
	}
}
func (Accounts) DeleteUser(c *gin.Context) {
	accountMutation.Lock()
	defer accountMutation.Unlock()
	err := access.RootDB(c).Transaction(func(tx *gorm.DB) error {
		s, err := access.Settings(tx)
		if err != nil {
			return err
		}
		id := c.Param("id")
		if id == s.InitialAdminID {
			return errors.New("初始管理员不能删除")
		}
		for _, model := range []any{&models.AccountSession{}, &models.AccountPlayback{}, &models.AccountProgress{}} {
			if err = tx.Where("user_id = ?", id).Delete(model).Error; err != nil {
				return err
			}
		}
		if err = tx.Where("owner_id = ?", id).Delete(&models.SearchFavorite{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Account{}, "id = ?", id).Error
	})
	if ResError(c, err) == nil {
		response.OkWithData(true, c)
	}
}
func (Accounts) SaveSubscription(c *gin.Context) {
	var in struct {
		models.TVSubscription
		Reset bool `json:"reset"`
	}
	if c.ShouldBindJSON(&in) != nil {
		c.AbortWithStatus(400)
		return
	}
	accountMutation.Lock()
	defer accountMutation.Unlock()
	token := ""
	err := access.RootDB(c).Transaction(func(tx *gorm.DB) error {
		if !access.ValidName(in.Name) || !access.LibrariesValid(tx, in.Libraries) {
			return errors.New("订阅名称或文件库无效")
		}
		if in.ID == "" {
			in.ID = core.GenerateUniqueID()
			in.Reset = true
		} else {
			var old models.TVSubscription
			if err := tx.First(&old, "id = ?", in.ID).Error; err != nil {
				return err
			}
			in.TokenHash = old.TokenHash
			in.Token = old.Token
		}
		if in.Reset {
			var err error
			token, err = access.TVToken(tx)
			if err != nil {
				return err
			}
			in.TokenHash = access.Hash(token)
			in.Token = token
		}
		if err := tx.Model(&models.AccountSettings{}).Where("id = 1").Update("TVManaged", true).Error; err != nil {
			return err
		}
		return tx.Save(&in.TVSubscription).Error
	})
	if ResError(c, err) == nil {
		response.OkWithData(gin.H{"subscription": in.TVSubscription, "token": token}, c)
	}
}
func (Accounts) DeleteSubscription(c *gin.Context) {
	if ResError(c, access.RootDB(c).Delete(&models.TVSubscription{}, "id = ?", c.Param("id")).Error) == nil {
		response.OkWithData(true, c)
	}
}

func (Accounts) Progress(c *gin.Context) {
	i := access.Get(c)
	db := access.RootDB(c)
	id := c.Param("id")
	if !i.Drama(db, id) {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	if i.UserID == "" {
		response.OkWithData(nil, c)
		return
	}
	p := models.AccountProgress{UserID: i.UserID, DramaSeriesID: id}
	if c.Request.Method == "GET" {
		err := db.First(&p, "user_id = ? AND drama_series_id = ?", i.UserID, id).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			ResError(c, err)
			return
		}
		response.OkWithData(p.Data, c)
		return
	}
	var in struct {
		Data string `json:"data"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.Data) > 4096 {
		c.AbortWithStatus(400)
		return
	}
	p.Data = in.Data
	if ResError(c, db.Save(&p).Error) == nil {
		response.OkWithData(true, c)
	}
}
