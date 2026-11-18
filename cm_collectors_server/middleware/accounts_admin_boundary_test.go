package middleware

import (
	"bytes"
	"cm_collectors_server/access"
	"cm_collectors_server/config"
	"cm_collectors_server/controllers"
	"cm_collectors_server/core"
	"cm_collectors_server/models"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

// Real handlers and a private database: blocked requests must leave the owner's
// credentials, privileges, preferences and personal records unchanged.
func TestReadersCannotMutateAdministrator(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	defer sqlDB.Close()
	if err := models.MigrateAccounts(db); err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.FilesBases{}, &models.Resources{}, &models.ResourcesDramaSeries{}); err != nil {
		t.Fatal(err)
	}
	if err := models.RegisterAccessScope(db); err != nil {
		t.Fatal(err)
	}
	previous := core.Config
	core.Config = &config.Config{General: config.General{TvBoxEnabled: true}}
	defer func() { core.Config = previous }()
	hash, err := access.Password("owner-pass")
	if err != nil {
		t.Fatal(err)
	}
	readerHash, err := access.Password("reader-pass")
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range []any{
		&models.Account{ID: "admin", Username: "owner", Admin: true, PasswordHash: hash, Theme: "default"},
		&models.Account{ID: "reader", Username: "reader", RoleID: "role", PasswordHash: readerHash},
		&models.AccountRole{ID: "role", Name: "readers", Libraries: []string{"library"}},
		&models.FilesBases{ID: "library"}, &models.Resources{ID: "resource", FilesBasesID: "library"},
		&models.ResourcesDramaSeries{ID: "episode", ResourcesID: "resource"},
		&models.AccountProgress{UserID: "admin", DramaSeriesID: "episode", Data: "owner-progress"},
		&models.SearchFavorite{ID: "owner-favorite", OwnerID: "admin", FilesBasesID: "library", Sort: 7},
		&models.SearchFavorite{ID: "reader-favorite", OwnerID: "reader", FilesBasesID: "library", Sort: 1},
		&models.TVSubscription{ID: "tv", Name: "TV", TokenHash: access.Hash("tv-key"), Libraries: []string{"library"}},
		&models.AccountSession{TokenHash: access.Hash("reader-session"), UserID: "reader", ExpiresAt: time.Now().Add(time.Hour)},
		&models.AccountSession{TokenHash: access.Hash("guest-session"), Guest: true, ExpiresAt: time.Now().Add(time.Hour)},
		&models.AccountSession{TokenHash: access.Hash("admin-session"), UserID: "admin", ExpiresAt: time.Now().Add(time.Hour)},
	} {
		if err := db.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Save(&models.AccountSettings{ID: 1, Enabled: true, InitialAdminID: "admin", GuestEnabled: true, GuestLibraries: []string{"library"}}).Error; err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.Use(accountAccess(func() *gorm.DB { return db }))
	router.POST("/api/accounts/users", AdminLoginApiMiddleware(), controllers.Accounts{}.SaveUser)
	router.DELETE("/api/accounts/users/:id", AdminLoginApiMiddleware(), controllers.Accounts{}.DeleteUser)
	router.PUT("/api/accounts/settings", AdminLoginApiMiddleware(), controllers.Accounts{}.Settings)
	router.POST("/api/accounts/roles", AdminLoginApiMiddleware(), controllers.Accounts{}.SaveRole)
	router.DELETE("/api/accounts/roles/:id", AdminLoginApiMiddleware(), controllers.Accounts{}.DeleteRole)
	router.POST("/api/auth/password", controllers.Accounts{}.Password)
	router.PUT("/api/auth/theme", controllers.Accounts{}.Theme)
	router.PUT("/api/auth/progress/:id", controllers.Accounts{}.Progress)
	router.PUT("/api/searchFavorites/:id", controllers.SearchFavorite{}.Update)
	router.DELETE("/api/searchFavorites/:id", controllers.SearchFavorite{}.Delete)
	call := func(method, path, cookie, body, claimedIdentity string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("adminToken", "forged-admin")
		req.Header.Set("X-CM-Identity", claimedIdentity)
		req.AddCookie(&http.Cookie{Name: "cm_session", Value: cookie})
		req.AddCookie(&http.Cookie{Name: "adminToken", Value: "forged-admin"})
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	var adminBefore models.Account
	db.First(&adminBefore, "id = ?", "admin")
	var settingsBefore models.AccountSettings
	db.First(&settingsBefore, 1)
	attacks := []struct{ method, path, body string }{
		{"POST", "/api/accounts/users", `{"id":"admin","username":"owner","admin":true,"password":"hijacked"}`},
		{"POST", "/api/accounts/users", `{"id":"reader","username":"reader","admin":true,"roleId":"role"}`},
		{"POST", "/api/accounts/users", `{"username":"intruder","admin":true,"password":"hijacked"}`},
		{"DELETE", "/api/accounts/users/admin", `{}`},
		{"PUT", "/api/accounts/settings", `{"enabled":false,"initialAdminId":"reader"}`},
		{"POST", "/api/accounts/roles", `{"id":"role","name":"readers","libraries":["library"],"admin":true}`},
		{"DELETE", "/api/accounts/roles/role", `{}`},
	}
	for _, actor := range []string{"", "reader-session", "guest-session"} {
		for _, attack := range attacks {
			w := call(attack.method, attack.path, actor, attack.body, "")
			if w.Code != 401 && w.Code != 403 {
				t.Fatalf("%s %s as %s: %d", attack.method, attack.path, actor, w.Code)
			}
		}
	}
	// A TV key cannot upgrade even an administrator cookie to management access.
	for _, attack := range attacks {
		if w := call(attack.method, attack.path+"?tvKey=tv-key", "admin-session", attack.body, ""); w.Code != 403 {
			t.Fatal("TV credential confused authority", w.Code)
		}
	}
	if w := call("POST", "/api/accounts/users", "reader-session", attacks[0].body, "true:admin"); w.Code != 409 {
		t.Fatal("forged identity header accepted", w.Code)
	}
	for _, actor := range []string{"reader-session", "guest-session"} {
		for _, method := range []string{"PUT", "DELETE"} {
			if w := call(method, "/api/searchFavorites/owner-favorite", actor, `{"ownerId":"admin","searchData":{"searchTextSlc":["overwrite"]}}`, ""); w.Code != 403 {
				t.Fatal("owner favorite accessible", w.Code)
			}
		}
	}
	if w := call("DELETE", "/api/searchFavorites/reader-favorite", "reader-session", `{}`, ""); w.Code != 200 {
		t.Fatal("owner cannot delete own favorite", w.Code)
	}
	var ownFavoriteCount int64
	db.Model(&models.SearchFavorite{}).Where("id = ?", "reader-favorite").Count(&ownFavoriteCount)
	if ownFavoriteCount != 0 {
		t.Fatal("own favorite deletion did not take effect")
	}
	if w := call("POST", "/api/auth/password", "guest-session", `{"id":"admin","userId":"admin","current":"owner-pass","password":"hijacked"}`, ""); w.Code != 403 {
		t.Fatal("guest password accepted", w.Code)
	}
	// Legitimate personal writes with forged owner/admin fields remain personal.
	for _, write := range []struct{ method, path, body string }{
		{"PUT", "/api/auth/theme", `{"theme":"bright","userId":"admin","admin":true}`},
		{"PUT", "/api/auth/progress/episode", `{"data":"reader-progress","userId":"admin"}`},
		{"POST", "/api/auth/password", `{"current":"reader-pass","password":"changed-pass","id":"admin","userId":"admin","admin":true}`},
	} {
		if w := call(write.method, write.path, "reader-session", write.body, ""); w.Code != 200 {
			t.Fatal("personal operation failed", w.Code, w.Body.String())
		}
	}
	var adminAfter, reader models.Account
	db.First(&adminAfter, "id = ?", "admin")
	db.First(&reader, "id = ?", "reader")
	var settingsAfter models.AccountSettings
	db.First(&settingsAfter, 1)
	if !reflect.DeepEqual(adminBefore, adminAfter) || !reflect.DeepEqual(settingsBefore, settingsAfter) {
		t.Fatal("administrator or system settings changed")
	}
	if reader.Admin || reader.RoleID != "role" || reader.Theme != "bright" || bcrypt.CompareHashAndPassword([]byte(reader.PasswordHash), []byte("changed-pass")) != nil {
		t.Fatal("personal writes escaped account boundary")
	}
	var progress models.AccountProgress
	db.First(&progress, "user_id = ? AND drama_series_id = ?", "admin", "episode")
	var favorite models.SearchFavorite
	db.First(&favorite, "id = ?", "owner-favorite")
	if progress.Data != "owner-progress" || favorite.OwnerID != "admin" || favorite.Sort != 7 {
		t.Fatal("administrator personal records changed")
	}
	var count int64
	db.Model(&models.Account{}).Count(&count)
	if count != 2 {
		t.Fatal("extra account created")
	}
	db.Model(&models.AccountSession{}).Where("user_id = ?", "admin").Count(&count)
	if count != 1 {
		t.Fatal("administrator session was revoked")
	}
}
