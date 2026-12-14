package routers

import (
	"cm_collectors_server/controllers"
	"cm_collectors_server/core"
	"cm_collectors_server/internal/selfupdate"
	"cm_collectors_server/middleware"
	"embed"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

/*
*初始化路由
 */
func InitRouter(router *gin.Engine, htmlFS *embed.FS) *gin.Engine {
	router.Use(middleware.UpdateMaintenance())
	router.Use(middleware.AccountAccess())
	//设置信任ip
	router.SetTrustedProxies([]string{"127.0.0.1", "0.0.0.0"})

	embeddedFolderCreateStaticRoutes := EmbeddedFolderCreateStaticRoutes{
		Router:     router,
		Efs:        *htmlFS,
		FolderName: "html",
	}
	if err := embeddedFolderCreateStaticRoutes.Register(); err != nil {
		log.Fatalf("注册静态文件失败: %v", err)
	}
	router.GET("/", func(c *gin.Context) {
		data, _ := htmlFS.ReadFile("html/index.html")
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})

	router.Static("/api/performerFace", "./db/performerFace")
	router.Static("/api/resCoverPoster", "./db/resCoverPoster")
	SFMRouter(router)
	publicRouter(router)
	AdminRouter(router)
	healthRoute(router)
	router.NoRoute(handleNoRoute)
	return router
}

func handleNoRoute(c *gin.Context) {
	// 对于非API路由，返回index.html让Vue Router处理前端路由
	if !strings.HasPrefix(c.Request.URL.Path, "/api/") {
		c.Redirect(http.StatusFound, "/")
		return
	}
	// API路由返回404错误
	c.JSON(http.StatusNotFound, gin.H{"error": "404 Not Found"})
}

func healthRoute(router *gin.Engine) {
	router.GET("/health", handleHealth)
	router.GET("/api/health", handleHealth)
	router.GET("/api/app/shutdown", controllers.App{}.Shutdown)
}
func handleHealth(c *gin.Context) {
	db, err := core.DBS().DB()
	if err != nil || db.PingContext(c.Request.Context()) != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "version": selfupdate.Version, "updateToken": os.Getenv("CM_UPDATE_TOKEN")})
}

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func publicRouter(router *gin.Engine) {
	routerGroup := router.Group("/api")
	routerGroup.GET("/auth/status", controllers.Accounts{}.Status)
	routerGroup.POST("/auth/login", controllers.Accounts{}.Login)
	routerGroup.POST("/auth/logout", controllers.Accounts{}.Logout)
	routerGroup.POST("/auth/password", controllers.Accounts{}.Password)
	routerGroup.PUT("/auth/theme", controllers.Accounts{}.Theme)
	routerGroup.POST("/auth/media/:dramaSeriesId", controllers.Accounts{}.Media)
	routerGroup.GET("/auth/progress/:id", controllers.Accounts{}.Progress)
	routerGroup.PUT("/auth/progress/:id", controllers.Accounts{}.Progress)

	routerGroup.POST("/login/admin", controllers.Login{}.Admin)
	routerGroup.GET("/updateSoftConfig", controllers.App{}.GetUpdateSoftConfig)

	routerGroup.GET("/app/data", controllers.App{}.Data)
	routerGroup.GET("/tag/data/:filesBasesId", controllers.Tag{}.TagData)
	routerGroup.GET("/tag/list/filesBasesId/:filesBasesId", controllers.Tag{}.TagList_FilesBasesId)
	routerGroup.GET("/tag/list/tagClassId/:tagClassId", controllers.Tag{}.TagList_TagClassId)
	routerGroup.GET("/tagClass/list/:filesBasesId", controllers.Tag{}.TagClassList)

	routerGroup.GET("/filesBases/info/:id", controllers.FilesBases{}.InfoDetails)
	routerGroup.GET("/filesBases/config/:id/:configType", controllers.FilesBases{}.Config)

	routerGroup.GET("/performer/info/:id", controllers.Performer{}.Info)
	routerGroup.POST("performer/basicList", controllers.Performer{}.BasicList)
	routerGroup.GET("/performer/dataList/ids/:ids", controllers.Performer{}.DataListByIds)
	routerGroup.GET("/performer/dataList/:performerBasesId/:fetchCount/:page/:limit", controllers.Performer{}.DataList)
	routerGroup.POST("/performer/list/top/preferred", controllers.Performer{}.ListTopPreferredPerformers)
	routerGroup.GET("/performer/recycleBin/:performerBasesId", controllers.Performer{}.RecycleBin)
	routerGroup.GET("/performerTag/data/:performerBasesId", controllers.PerformerTag{}.Data)

	routerGroup.GET("/resource/info/:resourceId", controllers.Resource{}.Info)
	routerGroup.POST("/resource/dataList", controllers.Resource{}.DataList)
	routerGroup.POST("/resource/groups/summaries", controllers.ResourceGroups{}.Summaries)
	routerGroup.POST("/resource/categoryBrowse/summaries", controllers.CategoryBrowse{}.Summaries)
	routerGroup.POST("/resource/categoryBrowse/members", controllers.CategoryBrowse{}.Members)
	routerGroup.GET("/resource/groups/:filesBasesId/:groupId", controllers.ResourceGroups{}.Info)
	routerGroup.POST("/resource/fileSizeStats", controllers.Resource{}.FileSizeStats)
	routerGroup.GET("/videoMoments/:id/cover", controllers.VideoMoments{}.Cover)
	routerGroup.GET("/videoMoments", controllers.VideoMoments{}.List)
	routerGroup.GET("/videoMoments/library", controllers.VideoMoments{}.ListLibrary)
	routerGroup.POST("/videoMoments", controllers.VideoMoments{}.Save)
	routerGroup.PUT("/videoMoments/:id", controllers.VideoMoments{}.Save)
	routerGroup.DELETE("/videoMoments/:id", controllers.VideoMoments{}.Delete)
	routerGroup.GET("/videoPreviews/:id", controllers.VideoMoments{}.Preview)
	routerGroup.DELETE("/videoPreviews/:id", controllers.VideoMoments{}.DeletePreview)
	routerGroup.POST("/videoPreviews/:id", controllers.VideoMoments{}.Queue)
	routerGroup.POST("/videoPreviews/:id/playback", controllers.VideoMoments{}.QueueOnPlayback)
	routerGroup.GET("/videoPreviews/:id/image/:index", controllers.VideoMoments{}.Image)
	routerGroup.GET("/searchFavorites/:filesBasesId", controllers.SearchFavorite{}.List)
	routerGroup.POST("/searchFavorites", controllers.SearchFavorite{}.Create)
	routerGroup.PUT("/searchFavorites/:id", controllers.SearchFavorite{}.Update)
	routerGroup.DELETE("/searchFavorites/:id", controllers.SearchFavorite{}.Delete)
	routerGroup.GET("/resource/dataListCasualView/:filesBasesId/:quantity", controllers.Resource{}.DataListCasualView)
	routerGroup.GET("/resource/dataListHistory/:filesBasesId/:quantity", controllers.Resource{}.DataListHistory)
	routerGroup.GET("/resource/dataListHot/:filesBasesId/:quantity", controllers.Resource{}.DataListHot)
	routerGroup.POST("/resource/list/ids", controllers.Resource{}.ListIds)
	routerGroup.GET("/resource/count/:filesBasesId/:performerId", controllers.Resource{}.DataCountByPerformerId)
	routerGroup.GET("/resource/sampleImages/:resourceId", controllers.Resource{}.SampleImages)
	routerGroup.GET("/resource/sampleData/:resourceId", controllers.Resource{}.SampleImageData)

	routerGroup.GET("/resourceDramaSeries/info/:dramaSeriesId", controllers.ResourceDramaSeries{}.Info)

	routerGroup.GET("play/video/info/:dramaSeriesId", controllers.Play{}.PlayVideoInfo)
	routerGroup.GET("play/open/resource/:resourceId", controllers.Play{}.PlayOpenResource)
	routerGroup.GET("play/open/dramaSeries/:dramaSeriesId", controllers.Play{}.PlayOpenDramaSeries)
	routerGroup.GET("play/open/resource/folder/:resourceId", controllers.Play{}.PlayOpenResourceFolder)
	routerGroup.GET("/play/update/:resourceId", controllers.Play{}.PlayUpdate)

	routerGroup.GET("/video/m3u8/:dramaSeriesId/:videoM3u8", controllers.Play{}.VideoM3u8)
	routerGroup.GET("/video/m3u8/stream/:dramaSeriesId/:start/:duration/:ts", middleware.VideoStreamRateLimitMiddleware(), controllers.Play{}.VideoM3u8StreamHLS)

	routerGroup.GET("/video/mp4/:dramaSeriesId/:videoMp4", middleware.VideoStreamRateLimitMiddleware(), controllers.Play{}.PlayVideoMP4)
	routerGroup.GET("/video/mp4/:dramaSeriesId/v.srt", controllers.Play{}.VideoSubtitle)
	routerGroup.GET("/video/mp4/:dramaSeriesId/v.ass", controllers.Play{}.VideoSubtitle)
	routerGroup.GET("/video/subtitle/:dramaSeriesId", controllers.Play{}.VideoSubtitle)

	routerGroup.GET("files/list/image/:dramaSeriesId", controllers.FilesCL{}.FilesList_Image)
	routerGroup.GET("files/image/:dramaSeriesId/:fileNameBase64", controllers.FilesCL{}.Files_Image) //Query("thumbWidth")缩率图宽度,Query("thumbLevel") 缩率图质量

	// 添加TVBox相关路由
	routerGroup.GET("/tvbox/home", controllers.TVBox{}.Home)
	routerGroup.GET("/tvbox/:tvKey", controllers.TVBox{}.Home)
	routerGroup.GET("/tvbox/sites/videos", controllers.TVBox{}.Videos)
	routerGroup.GET("/tvbox/recommend/list", controllers.TvboxRecommend{}.List)
}

func AdminRouter(router *gin.Engine) {
	routerGroup := router.Group("/api", middleware.AdminLoginApiMiddleware())
	routerGroup.GET("/accounts", controllers.Accounts{}.Management)
	routerGroup.PUT("/accounts/settings", controllers.Accounts{}.Settings)
	routerGroup.PUT("/accounts/tvbox", controllers.Accounts{}.TVSettings)
	routerGroup.POST("/accounts/users", controllers.Accounts{}.SaveUser)
	routerGroup.DELETE("/accounts/users/:id", controllers.Accounts{}.DeleteUser)
	routerGroup.POST("/accounts/roles", controllers.Accounts{}.SaveRole)
	routerGroup.DELETE("/accounts/roles/:id", controllers.Accounts{}.DeleteRole)
	routerGroup.POST("/accounts/subscriptions", controllers.Accounts{}.SaveSubscription)
	routerGroup.DELETE("/accounts/subscriptions/:id", controllers.Accounts{}.DeleteSubscription)
	routerGroup.GET("/update/check", controllers.Update{}.Check)
	routerGroup.GET("/update/status", controllers.Update{}.Status)
	routerGroup.POST("/update/download", controllers.Update{}.Download)
	routerGroup.POST("/update/install", controllers.Update{}.Install)
	routerGroup.POST("/update/cancel", controllers.Update{}.Cancel)
	routerGroup.POST("/videoPreviewCache/openFolder", controllers.VideoMoments{}.OpenCacheFolder)
	routerGroup.GET("/coverPreviewCache/settings", controllers.FFmpeg{}.CoverPreviewSettings)
	routerGroup.PUT("/coverPreviewCache/settings", controllers.FFmpeg{}.SaveCoverPreviewSettings)
	routerGroup.GET("/coverPreviewCache/status", controllers.FFmpeg{}.CoverPreviewStatus)
	routerGroup.POST("/coverPreviewCache/clear", controllers.FFmpeg{}.ClearCoverPreview)
	routerGroup.GET("/videoPreviewSetting", controllers.VideoMoments{}.Setting)
	routerGroup.PUT("/videoPreviewSetting", controllers.VideoMoments{}.SaveSetting)
	routerGroup.GET("/videoPreviewQueue", controllers.VideoMoments{}.QueueStatus)
	routerGroup.POST("/videoPreviewQueue/:action", controllers.VideoMoments{}.QueueControl)
	routerGroup.GET("/app/getConfig", controllers.App{}.GetConfig)
	routerGroup.PUT("/app/setConfig", controllers.App{}.SetConfig)

	routerGroup.POST("database/cleanup", controllers.App{}.DatabaseCleanup)
	routerGroup.GET("database/dbBackupList", controllers.App{}.DBBackupList)
	routerGroup.DELETE("database/deleteDbBackup/:fileName", controllers.App{}.DeleteDbBackup)
	routerGroup.GET("database/autoBackupState", controllers.App{}.AutoBackupState)
	routerGroup.GET("database/autoBackupList", controllers.App{}.AutoBackupList)
	routerGroup.POST("database/autoBackup/run", controllers.App{}.RunAutoBackup)
	routerGroup.DELETE("database/deleteAutoBackup/:fileName", controllers.App{}.DeleteAutoBackup)

	routerGroup.POST("resource/create", controllers.Resource{}.CreateResource)
	routerGroup.POST("resource/groups/names", controllers.ResourceGroups{}.Names)
	routerGroup.POST("resource/groups/manage/:action", controllers.ResourceGroups{}.Mutate)
	routerGroup.PUT("filesBases/resourceGroupDisplay", controllers.ResourceGroups{}.SetDisplay)
	routerGroup.PUT("filesBases/categoryBrowse", controllers.CategoryBrowse{}.Settings)
	routerGroup.PUT("resource/update", controllers.Resource{}.UpdateResource)
	routerGroup.PUT("resource/update/performer", controllers.Resource{}.UpdateResourcePerformer)
	routerGroup.PUT("resource/update/tag", controllers.Resource{}.UpdateResourceTag)
	routerGroup.POST("resource/batchSetPerformer", controllers.Resource{}.BatchSetPerformer)
	routerGroup.PUT("resource/batchSetTag", controllers.Resource{}.BatchSetTag)
	routerGroup.PUT("resource/batchSetStars", controllers.Resource{}.BatchSetStars)
	routerGroup.PUT("resource/pinToTop", controllers.Resource{}.PinToTop)
	routerGroup.PUT("resource/swapAddTime", controllers.Resource{}.SwapAddTime)
	routerGroup.GET("resource/deleted/list", controllers.Resource{}.ListDeletedResource)
	routerGroup.DELETE("resource/delete/:resourceId", controllers.Resource{}.DeleteResource)
	routerGroup.POST("resourceDramaSeries/searchPath", controllers.ResourceDramaSeries{}.SearchPath)
	routerGroup.POST("resourceDramaSeries/replacePath", controllers.ResourceDramaSeries{}.ReplacePath)
	routerGroup.GET("filesBases/shared/:module/:id", controllers.SharedConfig{}.Status)
	routerGroup.PUT("filesBases/shared/:module", controllers.SharedConfig{}.Save)
	routerGroup.PUT("filesBases/follow/:module/:id", controllers.SharedConfig{}.Follow)
	routerGroup.POST("filesBases/create", controllers.FilesBases{}.Create)
	routerGroup.PUT("filesBases/setData", controllers.FilesBases{}.SetFilesBases)
	routerGroup.PUT("filesBases/sort", controllers.FilesBases{}.Sort)
	routerGroup.PUT("filesBases/setConfig/filesBases", controllers.FilesBases{}.SetConfig_FilesBases)
	// 真实删除文件库：仅管理员可调用，业务层会拒绝删除仍包含资源记录的文件库。
	routerGroup.DELETE("filesBases/delete/:id", controllers.FilesBases{}.Delete)
	routerGroup.POST("performerBases/create", controllers.Performer{}.CreatePerformerBases)
	routerGroup.PUT("performerBases/update", controllers.Performer{}.PerformerBasesUpdate)
	routerGroup.GET("performerBases/export/:id", controllers.Performer{}.ExportPerformerBases)
	routerGroup.POST("performerBases/import", controllers.Performer{}.ImportPerformerBases)
	// 真实删除演员库：仅管理员可调用，业务层会拒绝删除仍包含演员或仍被文件库关联的演员库。
	routerGroup.DELETE("performerBases/delete/:id", controllers.Performer{}.DeletePerformerBases)
	routerGroup.POST("performer/create", controllers.Performer{}.CreatePerformer)
	routerGroup.PUT("performer/update", controllers.Performer{}.UpdatePerformer)
	routerGroup.PUT("performer/updateStatus", controllers.Performer{}.UpdatePerformerStatus)
	routerGroup.PUT("performer/batchSetStars", controllers.Performer{}.BatchSetStars)
	routerGroup.PUT("performer/batchUpdateStatus", controllers.Performer{}.BatchUpdateStatus)
	routerGroup.PUT("performer/batchSetTags", controllers.Performer{}.BatchSetTags)
	routerGroup.POST("performer/batchMigrate", controllers.Performer{}.BatchMigrate)
	routerGroup.DELETE("performer/delete/:id", controllers.Performer{}.DeletePerformer)
	routerGroup.POST("performer/migrate", controllers.Performer{}.MigratePerformer)
	routerGroup.POST("performerTagClass/create", controllers.PerformerTag{}.CreateClass)
	routerGroup.PUT("performerTagClass/update", controllers.PerformerTag{}.UpdateClass)
	routerGroup.DELETE("performerTagClass/delete/:id", controllers.PerformerTag{}.DeleteClass)
	routerGroup.POST("performerTag/create", controllers.PerformerTag{}.CreateTag)
	routerGroup.PUT("performerTag/update", controllers.PerformerTag{}.UpdateTag)
	routerGroup.DELETE("performerTag/delete/:id", controllers.PerformerTag{}.DeleteTag)
	routerGroup.PUT("performerTag/update/sort", controllers.PerformerTag{}.UpdateSort)
	routerGroup.GET("performerAvatarLibrary/status", controllers.PerformerAvatarLibrary{}.Status)
	routerGroup.POST("performerAvatarLibrary/updateDataFile", controllers.PerformerAvatarLibrary{}.UpdateDataFile)
	routerGroup.POST("performerAvatarLibrary/clearImageCache", controllers.PerformerAvatarLibrary{}.ClearImageCache)
	routerGroup.GET("performerAvatarLibrary/candidates/:performerId", controllers.PerformerAvatarLibrary{}.Candidates)
	routerGroup.GET("performerAvatarLibrary/batchActors/:performerBasesId/:page/:limit", controllers.PerformerAvatarLibrary{}.BatchActors)
	routerGroup.GET("performerAvatarLibrary/batchActorIds/:performerBasesId", controllers.PerformerAvatarLibrary{}.BatchActorIDs)
	// 预览仍走管理员鉴权；前端以带管理令牌的请求加载 Blob，避免公开远程图片代理。
	routerGroup.GET("performerAvatarLibrary/preview/:performerId/:candidateId", controllers.PerformerAvatarLibrary{}.PreviewImage)
	routerGroup.POST("performerAvatarLibrary/apply", controllers.PerformerAvatarLibrary{}.Apply)
	routerGroup.POST("performerAvatarLibrary/batchPreview", controllers.PerformerAvatarLibrary{}.BatchPreview)
	routerGroup.POST("performerAvatarLibrary/batchApply", controllers.PerformerAvatarLibrary{}.BatchApply)
	routerGroup.GET("performerAvatarLibrary/batchProgress/:batchId", controllers.PerformerAvatarLibrary{}.BatchProgress)
	routerGroup.POST("tag/create", controllers.Tag{}.CreateTag)
	routerGroup.PUT("tag/update", controllers.Tag{}.UpdateTag)
	routerGroup.DELETE("tag/delete/:tagId", controllers.Tag{}.DeleteTag)
	routerGroup.POST("tagClass/create", controllers.Tag{}.CreateTagClass)
	routerGroup.PUT("tagClass/update", controllers.Tag{}.UpdateTagClass)
	routerGroup.DELETE("tagClass/delete/:tagClassId", controllers.Tag{}.DeleteTagClass)
	routerGroup.PUT("tag/update/sort", controllers.Tag{}.UpdateSort)
	routerGroup.POST("tag/import", controllers.Tag{}.ImportTag)

	routerGroup.POST("FFmpeg/getVideoThumbnails", controllers.FFmpeg{}.GetVideoThumbnails)

	routerGroup.POST("importData/scanDiskImportPaths", controllers.ImportData{}.ScanDiskImportPaths)
	routerGroup.POST("importData/scanDiskImportData", controllers.ImportData{}.ScanDiskImportData)
	routerGroup.POST("importData/batch", controllers.ImportData{}.Batch)
	routerGroup.POST("importData/updateScanDiskConfig", controllers.ImportData{}.UpdateScanDiskConfig)

	routerGroup.GET("scraper/configs", controllers.Scraper{}.ScraperConfigs)
	routerGroup.POST("scraper/updateConfig", controllers.ImportData{}.UpdateScraperConfig)
	routerGroup.POST("scraper/pretreatment", controllers.Scraper{}.Pretreatment)
	routerGroup.POST("scraper/scraperDataProcess", controllers.Scraper{}.ScraperDataProcess)

	routerGroup.POST("scraper/searchScraperPerformer", controllers.Scraper{}.SearchScraperPerformer)
	routerGroup.POST("scraper/scraperPerformerDataProcess", controllers.Scraper{}.ScraperPerformerDataProcess)
	routerGroup.POST("scraper/scraperOneResourceDataProcess", controllers.Scraper{}.ScraperOneResourceDataProcess)
	routerGroup.POST("scraper/scraperOnePerformerDataProcess", controllers.Scraper{}.ScraperOnePerformerDataProcess)

	routerGroup.GET("cronJobs/list", controllers.CronJobs{}.List)
	routerGroup.GET("cronJobs/exec/:cronJobsId", controllers.CronJobs{}.Exec)
	routerGroup.POST("cronJobs/create", controllers.CronJobs{}.Create)
	routerGroup.PUT("cronJobs/update", controllers.CronJobs{}.Update)
	routerGroup.DELETE("cronJobs/delete/:cronJobsId", controllers.CronJobs{}.Delete)

	routerGroup.POST("tvbox/recommend/add/:resourceId", controllers.TvboxRecommend{}.Add)
	routerGroup.DELETE("tvbox/recommend/delete/:id", controllers.TvboxRecommend{}.Delete)
	routerGroup.PUT("tvbox/recommend/sort", controllers.TvboxRecommend{}.UpdateSort)

	routerGroup.GET("videoFingerprint/stats", controllers.VideoFingerprint{}.Stats)
	routerGroup.GET("videoFingerprint/queryDuplicates", controllers.VideoFingerprint{}.QueryDuplicates)
	routerGroup.GET("videoFingerprint/triggerCompute", controllers.VideoFingerprint{}.TriggerCompute)
	routerGroup.GET("videoFingerprint/reScan", controllers.VideoFingerprint{}.ReScan)
	routerGroup.GET("videoFingerprint/taskStatus", controllers.VideoFingerprint{}.TaskStatus)
	routerGroup.PUT("videoFingerprint/resetFailed", controllers.VideoFingerprint{}.ResetFailed)
	routerGroup.POST("videoFingerprint/deleteDramaSeries", controllers.VideoFingerprint{}.DeleteDramaSeries)
	routerGroup.DELETE("videoFingerprint/resetAll", controllers.VideoFingerprint{}.ResetAll)

	routerGroup.GET("aiTag/setting", controllers.AiTag{}.Setting)
	routerGroup.PUT("aiTag/setting", controllers.AiTag{}.SaveSetting)
	routerGroup.GET("aiTag/filesBases", controllers.AiTag{}.FilesBases)
	routerGroup.PUT("aiTag/filesBases", controllers.AiTag{}.SaveFilesBases)
	routerGroup.GET("aiTag/stats", controllers.AiTag{}.Stats)
	routerGroup.GET("aiTag/records", controllers.AiTag{}.Records)
	routerGroup.POST("aiTag/runOnce", controllers.AiTag{}.RunOnce)
	routerGroup.POST("aiTag/resetFailed", controllers.AiTag{}.ResetFailed)
	routerGroup.POST("aiTag/resetProcessing", controllers.AiTag{}.ResetProcessing)
	routerGroup.POST("aiTag/pause", controllers.AiTag{}.Pause)
	routerGroup.POST("aiTag/resume", controllers.AiTag{}.Resume)
	routerGroup.POST("aiTag/rescan", controllers.AiTag{}.Rescan)
	routerGroup.POST("aiTag/testService", controllers.AiTag{}.TestService)
	routerGroup.POST("aiTag/testConnection", controllers.AiTag{}.TestConnection)

	routerGroup.GET("videoMetadata/setting", controllers.VideoMetadata{}.Setting)
	routerGroup.PUT("videoMetadata/setting", controllers.VideoMetadata{}.SaveSetting)
	routerGroup.GET("videoMetadata/stats", controllers.VideoMetadata{}.Stats)
	routerGroup.GET("videoMetadata/info/:dramaSeriesId", controllers.VideoMetadata{}.Info)
	routerGroup.POST("videoMetadata/failures", controllers.VideoMetadata{}.Failures)
	routerGroup.POST("videoMetadata/bulk", controllers.VideoMetadata{}.Bulk)
	routerGroup.GET("videoMetadata/cleanupPreview", controllers.VideoMetadata{}.CleanupPreview)
	routerGroup.GET("videoMetadata/cleanupStatus", controllers.VideoMetadata{}.CleanupStatus)
	routerGroup.POST("videoMetadata/cleanup", controllers.VideoMetadata{}.StartCleanup)
	routerGroup.POST("videoMetadata/retry/:dramaSeriesId", controllers.VideoMetadata{}.RetryFailure)
	routerGroup.PUT("videoMetadata/classification", controllers.VideoMetadata{}.SetClassification)
	routerGroup.PUT("videoMetadata/manual", controllers.VideoMetadata{}.SaveManual)
	routerGroup.POST("videoMetadata/run", controllers.VideoMetadata{}.Run)
	routerGroup.GET("videoMetadata/taskStatus", controllers.VideoMetadata{}.TaskStatus)
	routerGroup.POST("videoMetadata/pause", controllers.VideoMetadata{}.Pause)
	routerGroup.POST("videoMetadata/resume", controllers.VideoMetadata{}.Resume)
	routerGroup.POST("videoMetadata/stop", controllers.VideoMetadata{}.Stop)

	routerGroup.GET("videoTranscode/list", controllers.VideoTranscode{}.List)
	routerGroup.GET("videoTranscode/capabilities", controllers.VideoTranscode{}.Capabilities)
	routerGroup.POST("videoTranscode/add", controllers.VideoTranscode{}.Add)
	routerGroup.PUT("videoTranscode/config", controllers.VideoTranscode{}.UpdateConfig)
	routerGroup.PUT("videoTranscode/editPlan/:id", controllers.VideoTranscode{}.SaveEditPlan)
	routerGroup.GET("videoTranscode/thumbnail/:id", controllers.VideoTranscode{}.Thumbnail)
	routerGroup.POST("videoTranscode/thumbnails/:id", controllers.VideoTranscode{}.ThumbnailBatch)
	routerGroup.POST("videoTranscode/transitionPreview/:id", controllers.VideoTranscode{}.TransitionPreview)
	routerGroup.POST("videoTranscode/start", controllers.VideoTranscode{}.Start)
	routerGroup.POST("videoTranscode/resetBatch", controllers.VideoTranscode{}.ResetBatch)
	routerGroup.POST("videoTranscode/retryReplacement/:id", controllers.VideoTranscode{}.RetryReplacement)
	routerGroup.POST("videoTranscode/saveVerifiedOutputAsNewFile/:id", controllers.VideoTranscode{}.SaveVerifiedOutputAsNewFile)
	routerGroup.POST("videoTranscode/pause", controllers.VideoTranscode{}.Pause)
	routerGroup.POST("videoTranscode/resume", controllers.VideoTranscode{}.Resume)
	routerGroup.GET("videoTranscode/status", controllers.VideoTranscode{}.QueueStatus)
	routerGroup.POST("videoTranscode/cancel/:id", controllers.VideoTranscode{}.Cancel)
	routerGroup.POST("videoTranscode/deleteBatch", controllers.VideoTranscode{}.DeleteBatch)
	routerGroup.DELETE("videoTranscode/delete/:id", controllers.VideoTranscode{}.Delete)
}
func SFMRouter(router *gin.Engine) {
	routerGroup := router.Group("/api", middleware.AdminLoginApiMiddleware())
	routerGroup.POST("sfm/pathDir", controllers.ServerFileManagement{}.PathDir)
	routerGroup.POST("sfm/searchFiles", controllers.ServerFileManagement{}.SearchFiles)
	routerGroup.POST("sfm/createFile", controllers.ServerFileManagement{}.CreateFile)
	routerGroup.POST("sfm/createFolder", controllers.ServerFileManagement{}.CreateFolder)
	routerGroup.POST("sfm/openFile", controllers.ServerFileManagement{}.OpenFile)
	routerGroup.POST("sfm/saveFile", controllers.ServerFileManagement{}.SaveFile)
	routerGroup.POST("sfm/renameFile", controllers.ServerFileManagement{}.RenameFile)
	routerGroup.POST("sfm/uploadFile", controllers.ServerFileManagement{}.UploadFile)
	routerGroup.GET("sfm/downloadFile", controllers.ServerFileManagement{}.DownloadFile)
	routerGroup.POST("sfm/copyFile", controllers.ServerFileManagement{}.CopyFile)
	routerGroup.POST("sfm/moveFile", controllers.ServerFileManagement{}.MoveFile)
	routerGroup.POST("sfm/compressFile", controllers.ServerFileManagement{}.CompressFile)
	routerGroup.POST("sfm/permissionsFile", controllers.ServerFileManagement{}.PermissionsFile)
	routerGroup.POST("/sfm/unCompressFile", controllers.ServerFileManagement{}.UnCompressFile)
	routerGroup.POST("sfm/deleteFile", controllers.ServerFileManagement{}.DeleteFile)
}
