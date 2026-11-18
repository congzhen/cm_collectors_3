package controllers

import (
	"bytes"
	"cm_collectors_server/access"
	"cm_collectors_server/config"
	"cm_collectors_server/core"
	"cm_collectors_server/datatype"
	"cm_collectors_server/models"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLoginThemeChoiceRequiresValidCredentials(t *testing.T) {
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
	db.Model(&models.AccountSettings{}).Where("id = 1").Update("enabled", true)
	hash, _ := access.Password("pass1234")
	db.Create(&models.Account{ID: "theme-user", Username: "reader", PasswordHash: hash, Theme: "default"})
	call := func(body string) int {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("accountDB", db)
		c.Request = httptest.NewRequest("POST", "/api/auth/login", bytes.NewBufferString(body))
		c.Request.RemoteAddr = "192.0.2.123:1234"
		Accounts{}.Login(c)
		return w.Code
	}
	check := func(want string) {
		var user models.Account
		if err := db.First(&user, "id = ?", "theme-user").Error; err != nil || user.Theme != want {
			t.Fatalf("theme=%s want=%s err=%v", user.Theme, want, err)
		}
	}
	if got := call(`{"username":"reader","password":"wrong","theme":"bright"}`); got != 401 {
		t.Fatal(got)
	}
	check("default")
	if got := call(`{"username":"reader","password":"pass1234","theme":"bright"}`); got != 200 {
		t.Fatal(got)
	}
	check("bright")
	if got := call(`{"username":"reader","password":"pass1234"}`); got != 200 {
		t.Fatal(got)
	}
	check("bright")
	if got := call(`{"username":"reader","password":"pass1234","theme":"invalid"}`); got != 400 {
		t.Fatal(got)
	}
	check("bright")
}

func TestLoginLimitExpiresIndividualAttempts(t *testing.T) {
	const ip = "login-window-test"
	now := time.Now()
	loginAttempts.Lock()
	loginAttempts.entries[ip] = append(make([]time.Time, 11), now)
	for n := 0; n < 11; n++ {
		loginAttempts.entries[ip][n] = now.Add(-2 * time.Minute)
	}
	loginAttempts.Unlock()
	t.Cleanup(func() {
		loginAttempts.Lock()
		delete(loginAttempts.entries, ip)
		loginAttempts.Unlock()
	})
	for n := 0; n < 11; n++ {
		if !allowLogin(ip) {
			t.Fatal("expired attempts still consume the limit")
		}
	}
	if allowLogin(ip) {
		t.Fatal("more than 12 attempts allowed within a minute")
	}
}

func TestLogoutOnlySucceedsAfterSessionRevocation(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	defer sqlDB.Close()
	if err := db.AutoMigrate(&models.AccountSession{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.AccountSession{TokenHash: access.Hash("logout-token")}).Error; err != nil {
		t.Fatal(err)
	}
	call := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("accountDB", db)
		c.Request = httptest.NewRequest("POST", "/api/auth/logout", nil)
		c.Request.AddCookie(&http.Cookie{Name: "cm_session", Value: "logout-token"})
		Accounts{}.Logout(c)
		return w
	}
	if err := db.Callback().Delete().Before("gorm:delete").Register("test:reject_delete", func(tx *gorm.DB) { tx.AddError(errors.New("delete failed")) }); err != nil {
		t.Fatal(err)
	}
	w := call()
	var result struct{ Status bool }
	json.Unmarshal(w.Body.Bytes(), &result)
	if result.Status || len(w.Result().Cookies()) != 0 {
		t.Fatal("failed revocation reported logout success")
	}
	db.Callback().Delete().Remove("test:reject_delete")
	w = call()
	json.Unmarshal(w.Body.Bytes(), &result)
	var count int64
	db.Model(&models.AccountSession{}).Count(&count)
	if !result.Status || count != 0 || len(w.Result().Cookies()) != 1 || w.Result().Cookies()[0].MaxAge >= 0 {
		t.Fatal("session not revoked", w.Body.String())
	}
}

func TestProgressReadDistinguishesMissingRecordFromDatabaseFailure(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	defer sqlDB.Close()
	if err := db.AutoMigrate(&models.Resources{}, &models.ResourcesDramaSeries{}, &models.AccountProgress{}); err != nil {
		t.Fatal(err)
	}
	db.Create(&models.Resources{ID: "resource", FilesBasesID: "library"})
	db.Create(&models.ResourcesDramaSeries{ID: "episode", ResourcesID: "resource"})
	call := func() bool {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("accountDB", db)
		c.Set("identity", &access.Identity{Enabled: true, Authenticated: true, UserID: "reader", Libraries: []string{"library"}})
		c.Params = gin.Params{{Key: "id", Value: "episode"}}
		c.Request = httptest.NewRequest("GET", "/api/auth/progress/episode", nil)
		Accounts{}.Progress(c)
		var result struct{ Status bool }
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result.Status
	}
	if !call() {
		t.Fatal("missing progress should be a successful empty read")
	}
	if err := db.Callback().Query().Before("gorm:query").Register("test:progress_failure", func(tx *gorm.DB) {
		if tx.Statement.Table == "account_progress" {
			tx.AddError(errors.New("progress database unavailable"))
		}
	}); err != nil {
		t.Fatal(err)
	}
	if call() {
		t.Fatal("database failure was reported as missing progress")
	}
}

func TestAccountModeMigrationPreservesSharedAndPersonalData(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	defer sqlDB.Close()
	if err = db.AutoMigrate(&models.Resources{}, &models.FilesBases{}, &models.VideoMoment{}); err != nil {
		t.Fatal(err)
	}
	if err = models.MigrateAccounts(db); err != nil {
		t.Fatal(err)
	}
	previous := core.Config
	core.Config = &config.Config{}
	defer func() { core.Config = previous }()
	now := datatype.CustomTime(time.Now())
	db.Create(&models.Resources{ID: "resource", FilesBasesID: "library", Stars: 5, LastPlayTime: &now, LastPlayFile: "movie.mp4"})
	db.Create(&models.VideoMoment{ID: "moment", ResourceID: "resource", Title: "保留的片段"})
	db.Create(&models.SearchFavorite{ID: "legacy", FilesBasesID: "library"})
	call := func(body string) {
		t.Helper()
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("accountDB", db)
		c.Request = httptest.NewRequest("PUT", "/api/accounts/settings", bytes.NewBufferString(body))
		c.Request.Header.Set("Content-Type", "application/json")
		Accounts{}.Settings(c)
		var result struct {
			Status bool
			Msg    string
		}
		json.Unmarshal(w.Body.Bytes(), &result)
		if !result.Status {
			t.Fatalf("settings: %s", w.Body.String())
		}
	}
	s, _ := access.Settings(db)
	if s.Enabled {
		t.Fatal("default must be off")
	}
	call(`{"enabled":true,"username":"owner","password":"test-password","guestLibraries":[],"tvManaged":true}`)
	s, _ = access.Settings(db)
	owner := s.InitialAdminID
	if owner == "" || !s.Enabled || s.TVManaged {
		t.Fatal("initialization incomplete", s)
	}
	// Only subscription management may enable TVManaged; account settings ignore
	// even a stale or explicitly supplied tvManaged field.
	core.Config.General.TvBoxEnabled = true
	if err := db.Create(&models.TVSubscription{ID: "independent-tv", Name: "TV", TokenHash: access.Hash("tv-key"), Libraries: []string{"library"}}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&models.AccountSettings{}).Where("id = 1").Update("TVManaged", true).Error; err != nil {
		t.Fatal(err)
	}
	checkTV := func() {
		t.Helper()
		settings, err := access.Settings(db)
		if err != nil || !settings.TVManaged || !core.Config.General.TvBoxEnabled {
			t.Fatal("account mode changed TV settings", settings, err)
		}
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("GET", "/api/tvbox/home?tvKey=tv-key", nil)
		identity, err := access.Resolve(c, db, settings)
		if err != nil || identity.SubscriptionID != "independent-tv" || !identity.Allows("library") || identity.Allows("secret") {
			t.Fatal("account mode changed subscription authorization", identity, err)
		}
	}
	checkTV()
	var favorite models.SearchFavorite
	db.First(&favorite, "id = ?", "legacy")
	if favorite.OwnerID != owner {
		t.Fatal("legacy favorites not migrated")
	}
	var history models.AccountPlayback
	db.First(&history, "user_id = ?", owner)
	if history.LastPlayFile != "movie.mp4" {
		t.Fatal("legacy history lost")
	}
	db.Create(&models.Account{ID: "reader", Username: "reader"})
	db.Create(&models.AccountPlayback{UserID: "reader", ResourceID: "resource", LastPlayFile: "reader-file", UpdatedAt: time.Now()})
	db.Create(&models.AccountSession{TokenHash: "old", UserID: owner})
	call(`{"enabled":false,"guestLibraries":[]}`)
	checkTV()
	s, _ = access.Settings(db)
	if s.Enabled || s.InitialAdminID != owner {
		t.Fatal("mode ownership changed")
	}
	var n int64
	db.Model(&models.AccountSession{}).Count(&n)
	if n != 0 {
		t.Fatal("mode change kept sessions")
	}
	var r models.Resources
	db.First(&r, "id = ?", "resource")
	if r.Stars != 5 {
		t.Fatal("shared stars lost")
	}
	db.Model(&models.VideoMoment{}).Count(&n)
	if n != 1 {
		t.Fatal("shared moments lost")
	}
	db.Model(&models.AccountPlayback{}).Count(&n)
	if n != 2 {
		t.Fatal("personal history lost")
	}
	call(`{"enabled":true,"guestLibraries":[]}`)
	checkTV()
	db.Model(&models.Account{}).Count(&n)
	if n != 2 {
		t.Fatal("re-enabling recreated accounts")
	}
	db.Model(&models.AccountPlayback{}).Count(&n)
	if n != 2 {
		t.Fatal("re-enabling rewrote history")
	}
}

func TestSubscriptionUsesActualSettingsColumn(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	if err = db.AutoMigrate(&models.FilesBases{}); err != nil {
		t.Fatal(err)
	}
	if err = models.MigrateAccounts(db); err != nil {
		t.Fatal(err)
	}
	db.Create(&models.FilesBases{ID: "demo"})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("accountDB", db)
	c.Request = httptest.NewRequest("POST", "/api/accounts/subscriptions", bytes.NewBufferString(`{"name":"demo TV","libraries":["demo"]}`))
	c.Request.Header.Set("Content-Type", "application/json")
	Accounts{}.SaveSubscription(c)
	var result struct {
		Status bool
		Data   struct{ Token string }
	}
	json.Unmarshal(w.Body.Bytes(), &result)
	if !result.Status || result.Data.Token == "" {
		t.Fatalf("subscription failed: %s", w.Body.String())
	}
	if len(result.Data.Token) != 8 {
		t.Fatal("subscription key must be 8 characters")
	}
	for _, ch := range result.Data.Token {
		if !(ch >= '0' && ch <= '9' || ch >= 'A' && ch <= 'Z' || ch >= 'a' && ch <= 'z') {
			t.Fatal("subscription key must be alphanumeric")
		}
	}
	s, err := access.Settings(db)
	if err != nil || !s.TVManaged {
		t.Fatalf("subscription did not retire legacy access: %#v %v", s, err)
	}
	var saved models.TVSubscription
	if err := db.First(&saved).Error; err != nil || saved.Token != result.Data.Token || saved.TokenHash != access.Hash(saved.Token) {
		t.Fatal("subscription address was not persisted", err)
	}
	oldToken := saved.Token
	for _, reset := range []bool{false, true} {
		body, _ := json.Marshal(map[string]any{"id": saved.ID, "name": "renamed", "libraries": []string{"demo"}, "token": "forged", "reset": reset})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("accountDB", db)
		c.Request = httptest.NewRequest("POST", "/api/accounts/subscriptions", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		Accounts{}.SaveSubscription(c)
		if err := db.First(&saved, "id = ?", saved.ID).Error; err != nil {
			t.Fatal(err)
		}
		if saved.Token == "forged" || saved.TokenHash != access.Hash(saved.Token) || (reset == (saved.Token == oldToken)) {
			t.Fatal("editing/resetting corrupted subscription token")
		}
	}
}
