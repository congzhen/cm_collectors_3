package access

import (
	"cm_collectors_server/models"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestLoginCookieLastsOnlyForBrowserSession(t *testing.T) {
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
	for _, guest := range []bool{false, true} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "https://example.test/api/auth/login", nil)
		if err := SetSession(c, db, models.AccountSettings{}, "user", guest); err != nil {
			t.Fatal(err)
		}
		cookies := w.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("unexpected cookies: %v", cookies)
		}
		cookie := cookies[0]
		if cookie.Name != "cm_session" || cookie.MaxAge != 0 || !cookie.Expires.IsZero() {
			t.Fatalf("login must issue a non-persistent cookie: %v", cookie)
		}
		if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
			t.Fatal("cookie protections lost")
		}
		var session models.AccountSession
		if err := db.First(&session, "token_hash = ?", Hash(cookie.Value)).Error; err != nil {
			t.Fatal(err)
		}
		if !session.ExpiresAt.After(time.Now()) || session.Guest != guest {
			t.Fatal("invalid server session")
		}
	}
}
