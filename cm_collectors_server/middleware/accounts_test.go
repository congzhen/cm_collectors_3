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
	"go/ast"
	"go/parser"
	"go/token"
	"gorm.io/gorm"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestAccountGateAndRevocation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	defer sqlDB.Close()
	if err = db.AutoMigrate(&models.FilesBases{}, &models.ResourceGroupName{}, &models.Resources{}, &models.ResourcesDramaSeries{}, &models.SearchFavorite{}); err != nil {
		t.Fatal(err)
	}
	if err = models.MigrateAccounts(db); err != nil {
		t.Fatal(err)
	}
	previous := core.Config
	core.Config = &config.Config{General: config.General{TvBoxEnabled: true}}
	defer func() { core.Config = previous }()
	db.Create(&models.FilesBases{ID: "allowed"})
	for _, id := range []string{"member1", "member2"} {
		if err := db.Create(&models.Resources{ID: id, FilesBasesID: "allowed", AssociationGroupID: "series"}).Error; err != nil {
			t.Fatal(err)
		}
	}
	db.Create(&models.FilesBases{ID: "secret"})
	db.Create(&models.Resources{ID: "a", FilesBasesID: "allowed"})
	db.Create(&models.Resources{ID: "b", FilesBasesID: "secret"})
	db.Create(&models.ResourcesDramaSeries{ID: "episode", ResourcesID: "a"})
	db.Create(&models.ResourcesDramaSeries{ID: "secret-episode", ResourcesID: "b"})
	db.Create(&models.AccountProgress{UserID: "admin", DramaSeriesID: "episode", Data: "admin-progress"})
	db.Create(&models.AccountRole{ID: "role", Name: "reader", Libraries: []string{"allowed"}})
	hash, _ := access.Password("test-password")
	db.Create(&models.Account{ID: "user", Username: "user", RoleID: "role", PasswordHash: hash})
	db.Create(&models.Account{ID: "admin", Username: "admin", Admin: true, PasswordHash: hash})
	db.Save(&models.AccountSettings{ID: 1, Enabled: true, InitialAdminID: "admin", GuestEnabled: true, GuestLibraries: []string{"allowed"}, TVManaged: true})
	db.Create(&models.AccountSession{TokenHash: access.Hash("user-token"), UserID: "user", ExpiresAt: time.Now().Add(time.Hour)})
	db.Create(&models.AccountMediaTicket{TokenHash: access.Hash("media-token"), SessionHash: access.Hash("user-token"), DramaSeriesID: "episode", ExpiresAt: time.Now().Add(time.Hour)})
	db.Create(&models.AccountSession{TokenHash: access.Hash("admin-token"), UserID: "admin", ExpiresAt: time.Now().Add(time.Hour)})
	db.Create(&models.AccountSession{TokenHash: access.Hash("guest-token"), Guest: true, ExpiresAt: time.Now().Add(time.Hour)})
	db.Create(&models.TVSubscription{ID: "tv", Name: "TV", Libraries: []string{"allowed"}, TokenHash: access.Hash("tv-token")})
	router := gin.New()
	router.Use(accountAccess(func() *gorm.DB { return db }))
	ok := func(c *gin.Context) { c.Status(204) }
	router.GET("/api/resource/info/:resourceId", ok)
	router.POST("/api/resource/dataList", ok)
	router.POST("/api/resource/groups/manage/:action", AdminLoginApiMiddleware(), controllers.ResourceGroups{}.Mutate)
	router.POST("/api/resource/groups/summaries", ok)
	router.PUT("/api/resource/update", ok)
	router.POST("/api/videoMoments", ok)
	router.GET("/api/video/mp4/:dramaSeriesId/:videoMp4", ok)
	router.GET("/api/video/subtitle/:dramaSeriesId", ok)
	router.GET("/api/tvbox/home", ok)
	router.GET("/api/tvbox/:tvKey", ok)
	router.GET("/api/tvbox/recommend/list", ok)
	router.GET("/api/unknown", ok)
	router.POST("/api/auth/login", controllers.Accounts{}.Login)
	router.POST("/api/auth/logout", controllers.Accounts{}.Logout)
	router.PUT("/api/auth/theme", controllers.Accounts{}.Theme)
	router.POST("/api/accounts/subscriptions", AdminLoginApiMiddleware(), controllers.Accounts{}.SaveSubscription)
	router.DELETE("/api/accounts/subscriptions/:id", AdminLoginApiMiddleware(), controllers.Accounts{}.DeleteSubscription)
	router.GET("/api/auth/progress/:id", controllers.Accounts{}.Progress)
	router.PUT("/api/auth/progress/:id", controllers.Accounts{}.Progress)
	router.GET("/api/resCoverPoster/*filepath", ok)
	router.POST("/api/accounts/users", AdminLoginApiMiddleware(), controllers.Accounts{}.SaveUser)
	router.DELETE("/api/accounts/users/:id", AdminLoginApiMiddleware(), controllers.Accounts{}.DeleteUser)
	router.PUT("/api/accounts/settings", AdminLoginApiMiddleware(), controllers.Accounts{}.Settings)
	// Derive the management surface from the real router, so newly added
	// administrator endpoints are automatically covered by this regression.
	management := managementRoutes(t)
	management = append(management,
		managementRoute{"GET", "/api/play/open/resource/:resourceId"},
		managementRoute{"GET", "/api/play/open/dramaSeries/:dramaSeriesId"},
		managementRoute{"GET", "/api/play/open/resource/folder/:resourceId"},
		managementRoute{"GET", "/api/app/shutdown"},
		managementRoute{"GET", "/api/updateSoftConfig"},
		managementRoute{"PUT", "/api/videoMoments/:id"},
		managementRoute{"DELETE", "/api/videoMoments/:id"},
		managementRoute{"POST", "/api/videoPreviews/:id"},
		managementRoute{"POST", "/api/videoPreviews/:id/playback"},
		managementRoute{"DELETE", "/api/videoPreviews/:id"},
	)
	registered := map[string]bool{}
	for _, route := range router.Routes() {
		registered[route.Method+route.Path] = true
	}
	for _, route := range management {
		if !registered[route.method+route.path] {
			router.Handle(route.method, route.path, ok)
		}
	}
	call := func(method, path, token, body string) int {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.AddCookie(&http.Cookie{Name: "cm_session", Value: token})
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w.Code
	}
	checks := []struct {
		method, path, token, body string
		want                      int
	}{
		{"POST", "/api/resource/groups/manage/rename", "user-token", `{"filesBasesId":"allowed","name":"changed"}`, 403},
		{"POST", "/api/resource/groups/manage/rename", "guest-token", `{"filesBasesId":"allowed","name":""}`, 403},
		{"POST", "/api/resource/groups/manage/rename", "admin-token", `{"filesBasesId":"allowed","groupId":"series","name":"管理员命名"}`, 200},
		{"POST", "/api/resource/groups/summaries", "user-token", `{"filesBasesId":"allowed"}`, 204},
		{"POST", "/api/resource/groups/summaries", "user-token", `{"filesBasesId":"secret"}`, 403},
		{"PUT", "/api/auth/theme", "user-token", `{"theme":"bright","userId":"admin"}`, 200},
		{"PUT", "/api/auth/theme", "user-token", `{"theme":"invalid"}`, 400},
		{"PUT", "/api/auth/theme", "guest-token", `{"theme":"bright"}`, 403},
		{"PUT", "/api/auth/theme", "", `{"theme":"bright"}`, 401},
		{"PUT", "/api/auth/theme?tvKey=tv-token", "", `{"theme":"bright"}`, 403},
		{"PUT", "/api/auth/progress/secret-episode", "user-token", `{"data":"forbidden"}`, 403},
		{"GET", "/api/resCoverPoster/secret/cover.jpg", "user-token", "", 403},
		{"GET", "/api/resCoverPoster/allowed/../secret/cover.jpg", "user-token", "", 403},
		{"GET", "/api/resCoverPoster/allowed/cover.jpg", "guest-token", "", 204},
		{"POST", "/api/resource/dataList", "user-token", `{"FilesBasesId":"secret"}`, 403},
		{"POST", "/api/resource/dataList", "guest-token", `{"filesBasesId":"allowed","FILESBASESID":"secret"}`, 403},
		{"GET", "/api/video/mp4/episode/v.mp4?mediaKey=media-token", "", "", 204},
		{"GET", "/api/video/subtitle/episode?auto=true&mediaKey=media-token", "", "", 204},
		{"GET", "/api/video/subtitle/another?auto=true&mediaKey=media-token", "", "", 403},
		{"GET", "/api/video/subtitle/secret-episode?auto=true", "user-token", "", 403},
		{"GET", "/api/video/mp4/another/v.mp4?mediaKey=media-token", "", "", 403},
		{"GET", "/api/resource/info/a?mediaKey=media-token", "", "", 403},
		{"GET", "/api/resource/info/a", "", "", 401}, {"GET", "/api/resource/info/a", "user-token", "", 204}, {"GET", "/api/resource/info/b", "user-token", "", 403},
		{"POST", "/api/resource/dataList", "user-token", `{"filesBasesId":"secret"}`, 403}, {"PUT", "/api/resource/update", "user-token", `{}`, 403}, {"POST", "/api/videoMoments", "guest-token", `{}`, 403},
		{"GET", "/api/unknown", "user-token", "", 403}, {"GET", "/api/resource/info/b", "admin-token", "", 204},
		{"GET", "/api/tvbox/home", "admin-token", "", 403}, {"GET", "/api/tvbox/home?tvKey=tv-token", "", "", 204},
		{"GET", "/api/tvbox/tv-token", "", "", 204},
		{"GET", "/api/tvbox/invalid?tvKey=tv-token", "admin-token", "", 403},
		{"GET", "/api/video/mp4/episode/v.mp4?tvKey=tv-token", "", "", 204}, {"GET", "/api/resource/info/a?tvKey=tv-token", "", "", 403},
	}
	for _, v := range checks {
		if got := call(v.method, v.path, v.token, v.body); got != v.want {
			t.Errorf("%s %s: %d want %d", v.method, v.path, got, v.want)
		}
	}
	names, err := (models.ResourceGroups{}).Names(db, "allowed", []string{"series"})
	if err != nil || names["series"].Name != "管理员命名" {
		t.Fatal("管理员组名保存失败", names, err)
	}
	var themedUser, untouchedAdmin models.Account
	db.First(&themedUser, "id = ?", "user")
	db.First(&untouchedAdmin, "id = ?", "admin")
	if themedUser.Theme != "bright" || untouchedAdmin.Theme != "" {
		t.Fatal("theme ownership bypass", themedUser.Theme, untouchedAdmin.Theme)
	}
	if got := call("PUT", "/api/auth/progress/episode", "user-token", `{"userId":"admin","data":"reader-progress"}`); got != 200 {
		t.Fatal("personal progress write", got)
	}
	if got := call("PUT", "/api/auth/progress/episode", "guest-token", `{"userId":"admin","data":"guest-progress"}`); got != 200 {
		t.Fatal("visitor progress noop", got)
	}
	var progress []models.AccountProgress
	db.Order("user_id").Find(&progress)
	if len(progress) != 2 || progress[0].UserID != "admin" || progress[0].Data != "admin-progress" || progress[1].UserID != "user" || progress[1].Data != "reader-progress" {
		t.Fatalf("progress ownership bypass: %#v", progress)
	}
	// A stale tab still has the original page identity after another tab changes
	// the shared cookie. It must not write the current account's personal records.
	stale := httptest.NewRequest("PUT", "/api/auth/progress/episode", bytes.NewBufferString(`{"data":"stale-tab"}`))
	stale.Header.Set("Content-Type", "application/json")
	stale.Header.Set("X-CM-Identity", "true:user")
	stale.AddCookie(&http.Cookie{Name: "cm_session", Value: "admin-token"})
	staleResponse := httptest.NewRecorder()
	router.ServeHTTP(staleResponse, stale)
	if staleResponse.Code != 409 {
		t.Fatalf("stale tab accepted: %d", staleResponse.Code)
	}
	var unchanged models.AccountProgress
	db.First(&unchanged, "user_id = ? AND drama_series_id = ?", "admin", "episode")
	if unchanged.Data != "admin-progress" {
		t.Fatal("stale tab overwrote administrator progress")
	}
	for _, route := range management {
		path := route.path
		parts := strings.Split(path, "/")
		for n, part := range parts {
			if strings.HasPrefix(part, ":") {
				parts[n] = "a"
			}
		}
		path = strings.Join(parts, "/")
		for _, identity := range []string{"", "user-token", "guest-token"} {
			if got := call(route.method, path, identity, `{}`); got != 401 && got != 403 {
				t.Errorf("management %s %s accessible to %q: %d", route.method, path, identity, got)
			}
		}
		if got := call(route.method, path+"?tvKey=tv-token", "admin-token", `{}`); got != 403 {
			t.Errorf("TV key bypass on %s %s: %d", route.method, path, got)
		}
		if !registered[route.method+route.path] {
			if got := call(route.method, path, "admin-token", `{}`); got != 204 {
				t.Errorf("administrator blocked on %s %s: %d", route.method, path, got)
			}
		}
	}
	t.Logf("checked %d actual administrator routes for anonymous, user, visitor, TV and admin identities", len(management))
	// Explicit public-default access is independent of webpage login, but grants
	// no access to the administrator or general resource APIs.
	db.Model(&models.AccountSettings{}).Where("id = 1").Update("DefaultTVEnabled", true)
	for _, enabled := range []bool{false, true} {
		db.Model(&models.AccountSettings{}).Where("id = 1").Update("enabled", enabled)
		for _, endpoint := range []string{"/api/tvbox/home", "/api/video/mp4/secret-episode/v.mp4?tvKey=default"} {
			if got := call("GET", endpoint, "", ""); got != 204 {
				t.Fatalf("default TV blocked: %s %d", endpoint, got)
			}
		}
		if got := call("GET", "/api/resource/info/a?tvKey=default", "", ""); got != 403 {
			t.Fatal("default TV escaped media boundary", got)
		}
		if got := call("PUT", "/api/accounts/tvbox?tvKey=default", "", `{"enabled":false}`); got != 403 {
			t.Fatal("default TV could change settings", got)
		}
	}
	db.Model(&models.AccountSettings{}).Where("id = 1").Update("DefaultTVEnabled", false)
	if got := call("GET", "/api/video/mp4/episode/v.mp4?tvKey=default", "", ""); got != 403 {
		t.Fatal("disabled default media remains accessible", got)
	}
	if got := call("GET", "/api/tvbox/home?tvKey=tv-token", "", ""); got != 204 {
		t.Fatal("default switch disabled subscription", got)
	}
	// Logout must revoke both the cookie and external-player tickets for this
	// session, without revoking another device logged in to the same account.
	db.Create(&models.AccountSession{TokenHash: access.Hash("logout-device"), UserID: "user", ExpiresAt: time.Now().Add(time.Hour)})
	db.Create(&models.AccountMediaTicket{TokenHash: access.Hash("logout-media"), SessionHash: access.Hash("logout-device"), DramaSeriesID: "episode", ExpiresAt: time.Now().Add(time.Hour)})
	if got := call("POST", "/api/auth/logout", "logout-device", ""); got != 200 {
		t.Fatal("logout failed", got)
	}
	if got := call("GET", "/api/resource/info/a", "logout-device", ""); got != 401 {
		t.Fatal("logged out session still works", got)
	}
	if got := call("GET", "/api/video/mp4/episode/v.mp4?mediaKey=logout-media", "", ""); got != 403 {
		t.Fatal("logged out media ticket still works", got)
	}
	if got := call("GET", "/api/video/subtitle/episode?auto=true&mediaKey=logout-media", "", ""); got != 403 {
		t.Fatal("subtitles: logged out media ticket still works", got)
	}
	if got := call("GET", "/api/resource/info/a", "user-token", ""); got != 204 {
		t.Fatal("other device was logged out", got)
	}
	db.Create(&models.TVSubscription{ID: "rotation", Name: "rotation", Libraries: []string{"allowed"}, TokenHash: access.Hash("old-rotation")})
	if got := call("POST", "/api/accounts/subscriptions", "admin-token", `{"id":"rotation","name":"rotation","libraries":["allowed"],"reset":true}`); got != 200 {
		t.Fatal("reset subscription failed", got)
	}
	var rotated models.TVSubscription
	if err := db.First(&rotated, "id = ?", "rotation").Error; err != nil || len(rotated.Token) != 8 {
		t.Fatal("new short address missing", err)
	}
	if got := call("GET", "/api/tvbox/old-rotation", "", ""); got != 403 {
		t.Fatal("old subscription survives reset", got)
	}
	if got := call("GET", "/api/tvbox/"+rotated.Token, "", ""); got != 204 {
		t.Fatal("new address failed", got)
	}
	if got := call("GET", "/api/video/mp4/secret-episode/v.mp4?tvKey="+rotated.Token, "", ""); got != 403 {
		t.Fatal("new address exceeds library permission", got)
	}
	if got := call("DELETE", "/api/accounts/subscriptions/rotation", "admin-token", ""); got != 200 {
		t.Fatal("delete subscription failed", got)
	}
	if got := call("GET", "/api/tvbox/"+rotated.Token, "", ""); got != 403 {
		t.Fatal("deleted subscription still works", got)
	}
	req := httptest.NewRequest("GET", "/api/cronJobs/exec/a", nil)
	req.AddCookie(&http.Cookie{Name: "cm_session", Value: "admin-token"})
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatal("cross-site administrator GET was allowed", w.Code)
	}
	if got := call("PUT", "/api/accounts/settings", "admin-token", `{"enabled":true,"guestEnabled":false,"guestLibraries":["allowed"]}`); got != 200 {
		t.Fatal("disable guest", got)
	}
	if got := call("PUT", "/api/accounts/settings", "admin-token", `{"enabled":true,"guestEnabled":true,"guestLibraries":["allowed"]}`); got != 200 {
		t.Fatal("enable guest", got)
	}
	if got := call("GET", "/api/resource/info/a", "guest-token", ""); got != 401 {
		t.Fatal("old visitor session resurrected", got)
	}
	db.Model(&models.AccountRole{}).Where("id = ?", "role").Update("libraries", `[]`)
	if got := call("GET", "/api/video/mp4/episode/v.mp4?mediaKey=media-token", "", ""); got != 403 {
		t.Fatal("media role revocation ignored", got)
	}
	if got := call("GET", "/api/video/subtitle/episode?auto=true&mediaKey=media-token", "", ""); got != 403 {
		t.Fatal("subtitles: media role revocation ignored", got)
	}
	if got := call("GET", "/api/resource/info/a", "user-token", ""); got != 403 {
		t.Fatal("role revocation ignored", got)
	}
	db.Model(&models.AccountSettings{}).Where("id = 1").Update("guest_enabled", false)
	if got := call("GET", "/api/resource/info/a", "guest-token", ""); got != 401 {
		t.Fatal("guest revocation ignored", got)
	}
	db.Model(&models.TVSubscription{}).Where("id = ?", "tv").Update("disabled", true)
	if got := call("GET", "/api/tvbox/home?tvKey=tv-token", "", ""); got != 403 {
		t.Fatal("TV revocation ignored", got)
	}
	if got := call("POST", "/api/accounts/users", "admin-token", `{"id":"user","username":"user","roleId":"role","password":"new-password"}`); got != 200 {
		t.Fatal("reset failed", got)
	}
	if got := call("GET", "/api/resource/info/a", "user-token", ""); got != 401 {
		t.Fatal("old session survives reset", got)
	}
	db.First(&themedUser, "id = ?", "user")
	if themedUser.Theme != "bright" {
		t.Fatal("editing user erased personal theme")
	}
	if got := call("GET", "/api/video/mp4/episode/v.mp4?mediaKey=media-token", "", ""); got != 403 {
		t.Fatal("media ticket survives reset", got)
	}
	if err := access.ResetInitialAdministrator(db, "new-admin-pass"); err != nil {
		t.Fatal(err)
	}
	if got := call("GET", "/api/resource/info/b", "admin-token", ""); got != 401 {
		t.Fatal("old admin session survives local reset", got)
	}
	var u models.Account
	db.First(&u, "id = ?", "admin")
	if !u.MustChangePassword {
		t.Fatal("reset not forced")
	}
	// Resetting credentials must not touch the resource catalog.
	var n int64
	db.Model(&models.Resources{}).Count(&n)
	if n != 4 { // 两个原始资源和两个关联组成员
		t.Fatal("resources changed")
	}
	db.Model(&models.AccountSettings{}).Where("id = 1").Update("enabled", false)
	if got := call("PUT", "/api/auth/theme", "", `{"theme":"bright","userId":"user"}`); got != 200 {
		t.Fatal("legacy owner theme save failed", got)
	}
	db.First(&untouchedAdmin, "id = ?", "admin")
	if untouchedAdmin.Theme != "bright" {
		t.Fatal("disabled mode did not use initial administrator")
	}
	if got := call("GET", "/api/tvbox/recommend/list", "", ""); got != 204 {
		t.Errorf("legacy management blocked after mode disabled: %d", got)
	}
	if got := call("GET", "/api/tvbox/home", "", ""); got != 403 {
		t.Errorf("legacy subscription reopened: %d", got)
	}
	core.Config.General.IsAdminLogin = true
	if got := call("GET", "/api/tvbox/recommend/list", "", ""); got == 204 {
		t.Error("legacy management ignored configured admin login")
	}
}

type managementRoute struct{ method, path string }

func managementRoutes(t *testing.T) []managementRoute {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "../routers/index.routers.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var routes []managementRoute
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || (fn.Name.Name != "AdminRouter" && fn.Name.Name != "SFMRouter") {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch sel.Sel.Name {
			case "GET", "POST", "PUT", "DELETE", "PATCH":
			default:
				return true
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok {
				return true
			}
			path, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatal(err)
			}
			routes = append(routes, managementRoute{sel.Sel.Name, "/api/" + strings.TrimPrefix(path, "/")})
			return true
		})
	}
	if len(routes) < 100 {
		t.Fatalf("incomplete administrator route inventory: %d", len(routes))
	}
	return routes
}
func TestReadRouteRejectsNewMutations(t *testing.T) {
	i := &access.Identity{Enabled: true, UserID: "user"}
	for _, path := range []string{"/api/app/shutdown", "/api/play/open/resource/:resourceId", "/api/resource/deleted/list", "/api/videoPreviews/:id", "/api/video/erase", "/api/searchFavorites/exportAll"} {
		if readRoute(path, "DELETE", i) || readRoute(path, "PUT", i) {
			t.Fatal(path)
		}
	}
	for _, path := range []string{"/api/video/erase", "/api/searchFavorites/exportAll", "/api/app/shutdown", "/api/play/open/resource/:resourceId"} {
		if readRoute(path, "GET", i) {
			t.Fatal("unclassified GET allowed", path)
		}
	}
}
