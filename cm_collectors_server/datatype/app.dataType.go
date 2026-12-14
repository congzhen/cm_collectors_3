package datatype

import "cm_collectors_server/config"

type ResDataList struct {
	DataList any   `json:"dataList"`
	Total    int64 `json:"total"`
}

// ResourceFileSizeStats 统计当前资源筛选结果中可采集视频信息的全部分集。
// CountedFiles 只包含当前版本采集成功且文件大小有效的分集，
// 因此 stale、failed、processing 和尚未采集的分集都归入 UncountedFiles。
type ResourceFileSizeStats struct {
	TotalSize      int64 `json:"totalSize"`
	TotalFiles     int64 `json:"totalFiles"`
	CountedFiles   int64 `json:"countedFiles"`
	UncountedFiles int64 `json:"uncountedFiles"`
}

type E_resourceMode string

const (
	E_resourceMode_Movies    E_resourceMode = "movies"
	E_resourceMode_Comic     E_resourceMode = "comic"
	E_resourceMode_Atlas     E_resourceMode = "atlas"
	E_resourceMode_Files     E_resourceMode = "files"
	E_resourceMode_VideoLink E_resourceMode = "videoLink"
	E_resourceMode_NetDisk   E_resourceMode = "netDisk"
)

type E_cronJobsType string

const (
	E_cronJobsType_AutoAppend                E_cronJobsType = "autoAppend"
	E_cronJobsType_Import                    E_cronJobsType = "import"
	E_cronJobsType_ScraperResource           E_cronJobsType = "scraperResource"
	E_cronJobsType_ScraperPerformer          E_cronJobsType = "scraperPerformer"
	E_cronJobsType_Clear                     E_cronJobsType = "clear"
	E_cronJobsType_VideoFingerprint          E_cronJobsType = "videoFingerprint"
	E_cronJobsType_AiTag                     E_cronJobsType = "aiTag"
	E_cronJobsType_VideoMetadata             E_cronJobsType = "videoMetadata"
	E_cronJobsType_ClearPerformerAvatarCache E_cronJobsType = "clearPerformerAvatarCache"
)

type App_Config struct {
	LogoName             string `json:"logoName"`
	IsAdminLogin         bool   `json:"isAdminLogin"`
	Theme                string `json:"theme"`
	HomeMode             string `json:"homeMode"`
	AppearanceStyle      string `json:"appearanceStyle"`
	DetailsDialogStyle   string `json:"detailsDialogStyle"`
	HeaderStyle          string `json:"headerStyle"`
	CloseMobileDisplay   bool   `json:"closeMobileDisplay"`
	LargeMobilePlayer    string `json:"largeMobilePlayer"`
	LargeMobileShortSide int    `json:"largeMobileShortSide"`
	LargeMobileLongSide  int    `json:"largeMobileLongSide"`
	ClosePlayCloud       bool   `json:"closePlayCloud"`
	ClosePlayCloudDialog bool   `json:"closePlayCloudDialog"`
	PlayCloudMode        string `json:"playCloudMode"`
}

type App_Config_Scraper struct {
	UseBrowserPath bool   `json:"useBrowserPath"`
	BrowserPath    string `json:"browserPath"`
}

type App_SystemConfig struct {
	App_Config
	AdminPassword                string                        `json:"adminPassword"`
	Language                     string                        `json:"language"`
	NotAllowServerOpenFile       bool                          `json:"notAllowServerOpenFile"`
	AllowAppCloseServer          bool                          `json:"allowAppCloseServer"`
	Theme                        string                        `json:"theme"`
	PlayVideoFormats             []string                      `json:"playVideoFormats"`
	PlayAudioFormats             []string                      `json:"playAudioFormats"`
	WindowsStartNotRunApp        bool                          `json:"windowsStartNotRunApp"`
	TvBoxEnabled                 bool                          `json:"tvBoxEnabled"`
	VideoRateLimit               config.VideoRateLimit         `json:"videoRateLimit"`
	Scraper                      App_Config_Scraper            `json:"scraper"`
	TaryMenu                     []config.TaryMenu             `json:"taryMenu"`
	ServerFileManagementRootPath []string                      `json:"serverFileManagementRootPath"`
	AutoBackup                   config.AutoBackup             `json:"autoBackup"`
	PerformerAvatarLibrary       config.PerformerAvatarLibrary `json:"performerAvatarLibrary"`
}

// 用户类型
type UserType string

const (
	// 普通用户
	ENUM_UserType_Normal UserType = "normal"
	// 管理员用户
	ENUM_UserType_Admin UserType = "admin"
)

type DatabaseCleanupClearItem string

const (
	ENUM_DatabaseCleanupClearItem_Resource               DatabaseCleanupClearItem = "resource"
	ENUM_DatabaseCleanupClearItem_Performer              DatabaseCleanupClearItem = "performer"
	ENUM_DatabaseCleanupClearItem_Tags                   DatabaseCleanupClearItem = "tags"
	ENUM_DatabaseCleanupClearItem_TagClass               DatabaseCleanupClearItem = "tagClass"
	ENUM_DatabaseCleanupClearItem_FileDatabaseConfig     DatabaseCleanupClearItem = "fileDatabaseConfig"
	ENUM_DatabaseCleanupClearItem_ImportConfig           DatabaseCleanupClearItem = "importConfig"
	ENUM_DatabaseCleanupClearItem_ResourceScraperConfig  DatabaseCleanupClearItem = "resourceScraperConfig"
	ENUM_DatabaseCleanupClearItem_PerformerScraperConfig DatabaseCleanupClearItem = "performerScraperConfig"
	ENUM_DatabaseCleanupClearItem_GeneralConfig          DatabaseCleanupClearItem = "generalConfig"
	ENUM_DatabaseCleanupClearItem_CronJobs               DatabaseCleanupClearItem = "cronJobs"
)
