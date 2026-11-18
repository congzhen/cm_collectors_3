package processors

import (
	"cm_collectors_server/core"
	"cm_collectors_server/datatype"
	"cm_collectors_server/models"
	"fmt"
	"gorm.io/gorm"
)

type App struct {
	DB *gorm.DB `json:"-"`

	AppConfig      datatype.App_Config      `json:"appConfig"`
	FilesBases     *[]models.FilesBases     `json:"filesBases"`
	PerformerBases *[]models.PerformerBases `json:"performerBases"`
}

func resolveAppearanceStyle() string {
	if core.Config.General.AppearanceStyle == "classic" || core.Config.General.AppearanceStyle == "modern" {
		return core.Config.General.AppearanceStyle
	}
	if core.Config.General.HeaderStyle == "classic" || core.Config.General.HeaderStyle == "modern" {
		return core.Config.General.HeaderStyle
	}
	if core.Config.General.DetailsDialogStyle == "modern" {
		return "modern"
	}
	return "classic"
}

func (accountProcessor App) InitData() (*App, error) {
	filesBases, err := FilesBases{DB: accountProcessor.database()}.DataList()
	if err != nil {
		return nil, err
	}
	performerBases, err := PerformerBases{DB: accountProcessor.database()}.DataList()
	if err != nil {
		return nil, err
	}
	return &App{
		AppConfig: datatype.App_Config{
			LogoName:             core.Config.General.LogoName,
			IsAdminLogin:         core.Config.General.IsAdminLogin,
			Theme:                core.Config.General.Theme,
			HomeMode:             core.Config.General.HomeMode,
			AppearanceStyle:      resolveAppearanceStyle(),
			DetailsDialogStyle:   core.Config.General.DetailsDialogStyle,
			HeaderStyle:          core.Config.General.HeaderStyle,
			CloseMobileDisplay:   core.Config.General.CloseMobileDisplay,
			LargeMobilePlayer:    core.Config.General.LargeMobilePlayer,
			LargeMobileShortSide: core.Config.General.LargeMobileShortSide,
			LargeMobileLongSide:  core.Config.General.LargeMobileLongSide,

			ClosePlayCloud:       core.Config.General.ClosePlayCloud,
			ClosePlayCloudDialog: core.Config.General.ClosePlayCloudDialog,
			PlayCloudMode:        core.Config.General.PlayCloudMode,
		},
		FilesBases:     filesBases,
		PerformerBases: performerBases,
	}, nil
}

func (accountProcessor App) GetConfig() datatype.App_SystemConfig {
	config := datatype.App_SystemConfig{
		App_Config: datatype.App_Config{
			LogoName:             core.Config.General.LogoName,
			IsAdminLogin:         core.Config.General.IsAdminLogin,
			HomeMode:             core.Config.General.HomeMode,
			AppearanceStyle:      resolveAppearanceStyle(),
			DetailsDialogStyle:   core.Config.General.DetailsDialogStyle,
			HeaderStyle:          core.Config.General.HeaderStyle,
			CloseMobileDisplay:   core.Config.General.CloseMobileDisplay,
			LargeMobilePlayer:    core.Config.General.LargeMobilePlayer,
			LargeMobileShortSide: core.Config.General.LargeMobileShortSide,
			LargeMobileLongSide:  core.Config.General.LargeMobileLongSide,

			ClosePlayCloud:       core.Config.General.ClosePlayCloud,
			ClosePlayCloudDialog: core.Config.General.ClosePlayCloudDialog,
			PlayCloudMode:        core.Config.General.PlayCloudMode,
		},
		AdminPassword:          "",
		Language:               core.Config.General.Language,
		NotAllowServerOpenFile: core.Config.General.NotAllowServerOpenFile,
		AllowAppCloseServer:    core.Config.General.AllowAppCloseServer,
		Theme:                  core.Config.General.Theme,
		PlayVideoFormats:       core.Config.Play.PlayVideoFormats,
		PlayAudioFormats:       core.Config.Play.PlayAudioFormats,
		WindowsStartNotRunApp:  core.Config.General.WindowsStartNotRunApp,
		TvBoxEnabled:           core.Config.General.TvBoxEnabled,
		VideoRateLimit:         core.Config.General.VideoRateLimit,
		Scraper: datatype.App_Config_Scraper{
			BrowserPath:    core.Config.Scraper.BrowserPath,
			UseBrowserPath: core.Config.Scraper.UseBrowserPath,
		},
		TaryMenu:                     core.Config.TaryMenu,
		ServerFileManagementRootPath: core.GetConfig_ServerFileManagementRootPath(),
		AutoBackup:                   core.Config.AutoBackup,
		PerformerAvatarLibrary:       core.Config.PerformerAvatarLibrary,
	}
	return config
}

func (accountProcessor App) SetConfig(config datatype.App_SystemConfig) error {
	if config.LargeMobilePlayer == "" {
		config.LargeMobilePlayer = "desktop"
	}
	if config.LargeMobileShortSide == 0 {
		config.LargeMobileShortSide = 768
	}
	if config.LargeMobileLongSide == 0 {
		config.LargeMobileLongSide = 1024
	}
	if config.LargeMobilePlayer != "desktop" && config.LargeMobilePlayer != "mobile" {
		return fmt.Errorf("大屏移动设备播放器设置无效")
	}
	if config.LargeMobileShortSide < 320 || config.LargeMobileLongSide > 4096 || config.LargeMobileShortSide > config.LargeMobileLongSide {
		return fmt.Errorf("大屏尺寸需为 320–4096，且短边不能大于长边")
	}
	avatarSetting, err := normalizeAvatarLibrarySetting(datatype.PerformerAvatarLibrarySetting{
		CustomBaseURL:       config.PerformerAvatarLibrary.CustomBaseURL,
		DefaultStrategy:     datatype.PerformerAvatarStrategy(config.PerformerAvatarLibrary.DefaultStrategy),
		ClearCacheOnStartup: config.PerformerAvatarLibrary.ClearCacheOnStartup,
	})
	if err != nil {
		return err
	}
	if config.PerformerAvatarLibrary.CachePath == "" {
		config.PerformerAvatarLibrary.CachePath = core.Config.PerformerAvatarLibrary.CachePath
	}
	config.PerformerAvatarLibrary.CustomBaseURL = avatarSetting.CustomBaseURL
	config.PerformerAvatarLibrary.DefaultStrategy = string(avatarSetting.DefaultStrategy)
	config.PerformerAvatarLibrary.ClearCacheOnStartup = avatarSetting.ClearCacheOnStartup

	core.Config.General.LogoName = config.LogoName
	core.Config.General.IsAdminLogin = config.IsAdminLogin
	if config.AdminPassword != "" {
		core.Config.General.AdminPassword = config.AdminPassword
	}
	core.Config.General.Language = config.Language
	core.Config.General.NotAllowServerOpenFile = config.NotAllowServerOpenFile
	core.Config.General.AllowAppCloseServer = config.AllowAppCloseServer
	core.Config.General.Theme = config.Theme
	core.Config.General.HomeMode = config.HomeMode
	if config.AppearanceStyle != "classic" && config.AppearanceStyle != "modern" {
		config.AppearanceStyle = resolveAppearanceStyle()
	}
	core.Config.General.AppearanceStyle = config.AppearanceStyle
	// 兼容旧版本配置字段，确保回退到旧程序时仍能保持相同外观。
	config.DetailsDialogStyle = config.AppearanceStyle
	config.HeaderStyle = config.AppearanceStyle
	if config.DetailsDialogStyle == "" {
		config.DetailsDialogStyle = "classic"
	}
	core.Config.General.DetailsDialogStyle = config.DetailsDialogStyle
	if config.HeaderStyle == "" {
		config.HeaderStyle = "modern"
	}
	core.Config.General.HeaderStyle = config.HeaderStyle
	core.Config.General.CloseMobileDisplay = config.CloseMobileDisplay
	core.Config.General.LargeMobilePlayer = config.LargeMobilePlayer
	core.Config.General.LargeMobileShortSide = config.LargeMobileShortSide
	core.Config.General.LargeMobileLongSide = config.LargeMobileLongSide

	core.Config.General.ClosePlayCloud = config.ClosePlayCloud
	core.Config.General.ClosePlayCloudDialog = config.ClosePlayCloudDialog
	core.Config.General.PlayCloudMode = config.PlayCloudMode
	core.Config.General.WindowsStartNotRunApp = config.WindowsStartNotRunApp
	core.Config.General.TvBoxEnabled = config.TvBoxEnabled
	core.Config.Play.PlayVideoFormats = config.PlayVideoFormats
	core.Config.Play.PlayAudioFormats = config.PlayAudioFormats
	core.Config.General.VideoRateLimit = config.VideoRateLimit
	core.Config.Scraper.BrowserPath = config.Scraper.BrowserPath
	core.Config.Scraper.UseBrowserPath = config.Scraper.UseBrowserPath
	core.Config.TaryMenu = config.TaryMenu
	core.Config.ServerFileManagement.RootPath = config.ServerFileManagementRootPath
	core.Config.AutoBackup = config.AutoBackup
	core.Config.PerformerAvatarLibrary = config.PerformerAvatarLibrary
	if err := core.SaveConfig(); err != nil {
		return err
	}
	AutoBackup{}.CheckTimeTrigger("config")
	return nil
}

func (accountProcessor App) ShutdownAllowed() bool {
	return core.Config.General.AllowAppCloseServer
}
