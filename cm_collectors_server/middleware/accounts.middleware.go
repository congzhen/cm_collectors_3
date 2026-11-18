package middleware

import (
	"bytes"
	"cm_collectors_server/access"
	"cm_collectors_server/core"
	"cm_collectors_server/models"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
)

// AccountAccess is fail-closed: new endpoints require administrator permission
// until explicitly classified as a read/personal operation here.
func AccountAccess() gin.HandlerFunc { return accountAccess(core.DBS) }
func accountAccess(database func() *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.Next()
			return
		}
		db := database()
		c.Set("accountDB", db)
		s, err := access.Settings(db)
		if err != nil {
			c.AbortWithStatus(503)
			return
		}
		i, err := access.Resolve(c, db, s)
		if err != nil {
			c.AbortWithStatus(403)
			return
		}
		c.Set("identity", i)
		if i.MediaDramaID != "" && (!strings.HasPrefix(c.FullPath(), "/api/video/") || c.Param("dramaSeriesId") != i.MediaDramaID || !i.Authenticated || !i.Drama(db, i.MediaDramaID)) {
			c.AbortWithStatus(403)
			return
		}
		if s.Enabled || i.SubscriptionID != "" {
			c.Header("Cache-Control", "private, no-store")
			c.Header("Referrer-Policy", "no-referrer")
		}
		if origin := c.GetHeader("Origin"); origin != "" && c.Request.Method != "GET" && c.Request.Method != "HEAD" {
			u, e := url.Parse(origin)
			if e != nil || (u.Host != c.Request.Host && c.GetHeader("Sec-Fetch-Site") != "same-origin") {
				c.AbortWithStatus(403)
				return
			}
		}
		route := c.FullPath()
		method := c.Request.Method
		if expected := c.GetHeader("X-CM-Identity"); expected != "" && route != "/api/auth/status" && route != "/api/auth/login" && expected != i.ClientKey() {
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{"code": "identity_changed", "msg": "其他页面已切换账号，请重新登录"})
			return
		}
		// Cookie-authenticated GET actions also need protection against external
		// top-level navigations (SameSite=Lax sends cookies on those requests).
		if s.Enabled && i.SubscriptionID == "" && i.MediaDramaID == "" && c.GetHeader("Sec-Fetch-Site") == "cross-site" {
			c.AbortWithStatus(403)
			return
		}
		if route == "/api/auth/status" || route == "/api/auth/login" || route == "/api/auth/logout" {
			c.Next()
			return
		}
		if i.SubscriptionID != "" {
			if !strings.HasPrefix(route, "/api/tvbox/") && !strings.HasPrefix(route, "/api/video/") && !strings.HasPrefix(route, "/api/resCoverPoster/") {
				c.AbortWithStatus(403)
				return
			}
		} else {
			if s.TVManaged && !s.Enabled && route == "/api/tvbox/recommend/list" {
				// In legacy mode the administrator is authenticated by the old
				// middleware rather than Identity.Admin.
				AdminLoginApiMiddleware()(c)
				return
			}
			if s.TVManaged && (route == "/api/tvbox/home" || route == "/api/tvbox/sites/videos" || (route == "/api/tvbox/recommend/list" && !i.Admin)) {
				c.AbortWithStatusJSON(403, gin.H{"msg": "请使用带密钥的 TVBox 订阅地址"})
				return
			}
			if !s.Enabled {
				c.Next()
				return
			}
			if !i.Authenticated {
				c.AbortWithStatusJSON(401, gin.H{"msg": "请登录或选择访客进入"})
				return
			}
			if route == "/api/auth/password" {
				c.Next()
				return
			}
			if i.MustChangePassword {
				c.AbortWithStatusJSON(403, gin.H{"msg": "请先修改临时密码"})
				return
			}
			if i.Admin {
				c.Next()
				return
			}
		}
		if !readRoute(route, method, i) {
			c.AbortWithStatus(403)
			return
		}
		if !checkTarget(c, db, i) {
			c.AbortWithStatus(403)
			return
		}
		c.Next()
	}
}

func readRoute(r, m string, i *access.Identity) bool {
	if r == "/api/auth/theme" {
		return m == "PUT" && i.UserID != ""
	}
	if r == "/api/searchFavorites/:filesBasesId" && m == "GET" || r == "/api/searchFavorites" && m == "POST" || r == "/api/searchFavorites/:id" && (m == "PUT" || m == "DELETE") {
		return i.UserID != ""
	}
	if r == "/api/auth/progress/:id" {
		return m == "GET" || m == "PUT"
	}
	if m == "POST" {
		if r == "/api/auth/media/:dramaSeriesId" {
			return true
		}
		switch r {
		case "/api/resource/dataList", "/api/resource/groups/summaries", "/api/resource/categoryBrowse/summaries", "/api/resource/categoryBrowse/members", "/api/resource/fileSizeStats", "/api/resource/list/ids", "/api/performer/basicList", "/api/performer/list/top/preferred":
			return true
		}
		return false
	}
	if m != "GET" && m != "HEAD" {
		return false
	}
	switch r {
	case "/api/app/data", "/api/tag/data/:filesBasesId", "/api/tag/list/filesBasesId/:filesBasesId", "/api/tag/list/tagClassId/:tagClassId", "/api/tagClass/list/:filesBasesId", "/api/filesBases/info/:id", "/api/filesBases/config/:id/:configType", "/api/performer/info/:id", "/api/performer/dataList/ids/:ids", "/api/performer/dataList/:performerBasesId/:fetchCount/:page/:limit", "/api/performerTag/data/:performerBasesId", "/api/resource/info/:resourceId", "/api/resource/groups/:filesBasesId/:groupId", "/api/videoMoments/:id/cover", "/api/videoMoments", "/api/videoMoments/library", "/api/videoPreviews/:id", "/api/videoPreviews/:id/image/:index", "/api/resource/dataListCasualView/:filesBasesId/:quantity", "/api/resource/dataListHistory/:filesBasesId/:quantity", "/api/resource/dataListHot/:filesBasesId/:quantity", "/api/resource/count/:filesBasesId/:performerId", "/api/resource/sampleImages/:resourceId", "/api/resource/sampleData/:resourceId", "/api/resourceDramaSeries/info/:dramaSeriesId", "/api/play/video/info/:dramaSeriesId", "/api/play/update/:resourceId", "/api/files/list/image/:dramaSeriesId", "/api/files/image/:dramaSeriesId/:fileNameBase64", "/api/tvbox/home", "/api/tvbox/:tvKey", "/api/tvbox/sites/videos", "/api/tvbox/recommend/list":
		return true
	}
	switch r {
	case "/api/video/m3u8/:dramaSeriesId/:videoM3u8", "/api/video/m3u8/stream/:dramaSeriesId/:start/:duration/:ts", "/api/video/mp4/:dramaSeriesId/:videoMp4", "/api/video/mp4/:dramaSeriesId/v.srt", "/api/video/mp4/:dramaSeriesId/v.ass", "/api/video/subtitle/:dramaSeriesId", "/api/resCoverPoster/*filepath", "/api/performerFace/*filepath":
		return true
	}
	return false
}
func checkTarget(c *gin.Context, db *gorm.DB, i *access.Identity) bool {
	r := c.FullPath()
	library := func(id string) bool { return i.Allows(id) }
	resource := func(id string) bool { return i.Resource(db, id) }
	drama := func(id string) bool { return i.Drama(db, id) }
	performerBase := func(id string) bool {
		var n int64
		return db.Model(&models.FilesRelatedPerformerBases{}).Where("performerBases_id = ? AND filesBases_id IN ?", id, i.Libraries).Count(&n).Error == nil && n > 0
	}
	performer := func(id string) bool {
		var p models.Performer
		return db.First(&p, "id = ?", id).Error == nil && performerBase(p.PerformerBasesID)
	}
	for _, p := range c.Params {
		switch p.Key {
		case "filesBasesId":
			if !library(p.Value) {
				return false
			}
		case "resourceId":
			if !resource(p.Value) {
				return false
			}
		case "dramaSeriesId":
			if !drama(p.Value) {
				return false
			}
		case "performerBasesId":
			if !performerBase(p.Value) {
				return false
			}
		case "performerId":
			if !performer(p.Value) {
				return false
			}
		case "tagClassId":
			var t models.TagClass
			if db.First(&t, "id = ?", p.Value).Error != nil || !library(t.FilesBasesID) {
				return false
			}
		case "ids":
			for _, id := range strings.Split(p.Value, ",") {
				if !performer(id) {
					return false
				}
			}
		}
	}
	id := c.Param("id")
	if r == "/api/searchFavorites/:id" {
		var favorite models.SearchFavorite
		if db.First(&favorite, "id = ? AND owner_id = ?", id, i.UserID).Error != nil || !library(favorite.FilesBasesID) {
			return false
		}
	}
	if strings.HasPrefix(r, "/api/filesBases/") {
		if !library(id) {
			return false
		}
		if c.Param("configType") != "" && c.Param("configType") != "filesBases" && c.Param("configType") != "display" {
			return false
		}
	}
	if r == "/api/performer/info/:id" && !performer(id) {
		return false
	}
	if strings.HasPrefix(r, "/api/videoPreviews/") && !drama(id) {
		return false
	}
	if r == "/api/videoMoments/:id/cover" {
		var v models.VideoMoment
		if db.First(&v, "id = ?", id).Error != nil || !resource(v.ResourceID) {
			return false
		}
	}
	if r == "/api/resCoverPoster/*filepath" || r == "/api/performerFace/*filepath" {
		raw := strings.TrimPrefix(c.Param("filepath"), "/")
		if path.Clean(raw) != raw || strings.Contains(raw, "\\") {
			return false
		}
		parts := strings.Split(raw, "/")
		if len(parts) != 2 {
			return false
		}
		if strings.Contains(r, "resCoverPoster") {
			return library(parts[0])
		}
		return performerBase(parts[0])
	}
	for _, key := range []string{"filesBasesId", "countFilesBasesId", "resourceId", "dramaSeriesId"} {
		if v := c.Query(key); v != "" {
			switch key {
			case "filesBasesId", "countFilesBasesId":
				if !library(v) {
					return false
				}
			case "resourceId":
				if !resource(v) {
					return false
				}
			case "dramaSeriesId":
				if !drama(v) {
					return false
				}
			}
		}
	}
	if r == "/api/videoMoments" && c.Query("resourceId") == "" && c.Query("dramaSeriesId") == "" {
		return false
	}
	if r == "/api/videoMoments/library" && !library(c.Query("filesBasesId")) {
		return false
	}
	if c.Request.Method == http.MethodPost || c.Request.Method == http.MethodPut {
		b, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20+1))
		if err != nil || len(b) > 1<<20 {
			return false
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(b))
		var obj map[string]json.RawMessage
		if json.Unmarshal(b, &obj) != nil {
			return false
		}
		for key, val := range obj {
			// encoding/json binds struct field names case-insensitively. Validate
			// every spelling with the same rules before the handler binds it.
			key = strings.ToLower(key)
			var v string
			_ = json.Unmarshal(val, &v)
			switch key {
			case "filesbasesid", "filesbases_id":
				if !library(v) {
					return false
				}
			case "mainperformerbasesid":
				if !performerBase(v) {
					return false
				}
			case "resourceid":
				if !resource(v) {
					return false
				}
			case "dramaseriesid":
				if !drama(v) {
					return false
				}
			case "performerbasesids", "preferredids", "ids":
				var ids []string
				if json.Unmarshal(val, &ids) != nil {
					return false
				}
				for _, id := range ids {
					if key == "performerbasesids" {
						if !performerBase(id) {
							return false
						}
					} else if key == "ids" {
						if !resource(id) {
							return false
						}
					} else {
						if !performer(id) {
							return false
						}
					}
				}
			}
		}
	}
	return true
}
