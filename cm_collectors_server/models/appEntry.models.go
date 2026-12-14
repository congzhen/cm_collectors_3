package models

import (
	"cm_collectors_server/core"
	"cm_collectors_server/datatype"
	"cm_collectors_server/utils"
	"errors"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func DB_Init(db *gorm.DB) error {
	RegJoinTable(db)
	if err := AutoDatabase(db); err != nil {
		return err
	}
	if err := MigrateAccounts(db); err != nil {
		return err
	}
	return RegisterAccessScope(db)
}

// AutoMigrate 自动迁移数据库表结构，确保数据库中的表与指定的模型结构一致。
// 参数:
//
//	db - *gorm.DB: GORM 数据库连接实例，用于执行迁移操作。
//
// 返回值:
//
//	error: 如果迁移过程中发生错误，则返回错误信息；否则返回 nil。
func autoMigrate(db *gorm.DB) error {
	// 调用 GORM 的 AutoMigrate 方法，自动创建或更新数据库表结构
	return db.AutoMigrate(
		&FilesBases{},
		&FilesBasesSetting{},
		&SharedLibraryConfig{},
		&LibraryConfigFollow{},
		&FilesRelatedPerformerBases{},
		&Performer{},
		&PerformerBases{},
		&PerformerTagClass{},
		&PerformerTag{},
		&PerformersTags{},
		&Resources{},
		&ResourceGroupName{},
		&ResourcePlayDaily{},
		&ResourcesDirectors{},
		&ResourcesDramaSeries{},
		&ResourcesPerformers{},
		&ResourcesTags{},
		&Tag{},
		&TagClass{},
		&AiTagSetting{},
		&AiTagEnabledFilesBases{},
		&AiTagAnalysisRecord{},
		&ResourcesVideoMetadata{},
		&VideoMetadataSetting{},
		&VideoMetadataSettingFilesBases{},
		&VideoMetadataBatchTask{},
		&VideoMetadataBatchTaskFilesBases{},
		&VideoTranscodeTask{},
		&CronJobsFilesBases{},
		&TvboxRecommend{},
		&SearchFavorite{},
		&AutoBackupState{},
	)
}

func RegJoinTable(db *gorm.DB) {
	// 注册中间表模型
	db.SetupJoinTable(&Resources{}, "Tags", &ResourcesTags{})
	db.SetupJoinTable(&Resources{}, "Performers", &ResourcesPerformers{})
	db.SetupJoinTable(&Resources{}, "Directors", &ResourcesDirectors{})
	db.SetupJoinTable(&Performer{}, "Tags", &PerformersTags{})
	//db.SetupJoinTable(&Tag{}, "Resources", &ResourcesTags{})
}

// AutoDatabase 执行数据库迁移。
// 该函数使用 gormigrate 包来管理数据库模式的迁移，确保数据库结构与应用保持同步。
// 参数:
//
//	db *gorm.DB - 一个指向 gorm.DB 实例的指针，用于执行数据库操作。
//
// 返回值:
//
//	error - 如果迁移过程中发生错误，则返回该错误。
func AutoDatabase(db *gorm.DB) error {
	m := gormigrate.New(db, gormigrate.DefaultOptions, []*gormigrate.Migration{
		{
			ID: "coverPosterModeConvert",
			Migrate: func(tx *gorm.DB) error {
				// 首先检查 resources 表是否存在
				if !tx.Migrator().HasTable(&Resources{}) {
					// 表不存在，直接返回
					return nil
				}
				// 更新 resources 表中 coverPosterMode 字段，将非数字值替换为 0
				err := tx.Exec(`
					UPDATE resources 
					SET coverPosterMode = CASE 
						WHEN typeof(coverPosterMode) = 'integer' THEN coverPosterMode 
						WHEN length(trim(coverPosterMode, '0123456789')) < length(coverPosterMode) THEN coverPosterMode 
						ELSE '0' 
					END;
				`).Error
				if err != nil {
					core.LogErr(err)
					return err
				}
				return nil
			},
		},
		{
			ID: "initApp",
			Migrate: func(tx *gorm.DB) error {
				err := autoMigrate(tx)
				if err != nil {
					core.LogErr(err)
					return err
				}
				return nil
			},
		},
		{
			ID: "initData",
			Migrate: func(tx *gorm.DB) error {
				//获取文件集
				filesBasesDataList, err := FilesBases{}.DataList(tx)
				if err != nil {
					core.LogErr(err)
					return err
				}
				var firstFilesBasesId string
				createdAt := datatype.CustomTime(core.TimeNow())
				// 文件集不存在 创建一个文件集
				if len(*filesBasesDataList) > 0 {
					firstFilesBasesId = (*filesBasesDataList)[0].ID
				} else {
					// 创建默认文件集
					firstFilesBasesId = core.GenerateUniqueID()
					err := FilesBases{}.Create(tx, &FilesBases{ID: firstFilesBasesId, Name: "Default", Sort: 0, CreatedAt: &createdAt, Status: true})
					if err != nil {
						core.LogErr(err)
						return err
					}
				}
				// 获取文件集设置
				_, err = FilesBasesSetting{}.InfoByFilesBasesID(tx, firstFilesBasesId)
				if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
					core.LogErr(err)
					return err
				}
				// 文件集设置不存在时，创建
				if err == gorm.ErrRecordNotFound {
					err := FilesBasesSetting{}.CreateNull(tx, firstFilesBasesId)
					if err != nil {
						core.LogErr(err)
						return err
					}
				}
				// 获取演员集
				performerBasesDataList, err := PerformerBases{}.DataList(tx)
				if err != nil {
					core.LogErr(err)
					return err
				}
				var firstPerformerBasesId string
				// 演员集不存在时，创建
				if len(*performerBasesDataList) > 0 {
					firstPerformerBasesId = (*performerBasesDataList)[0].ID
				} else {
					// 创建默认演员集
					firstPerformerBasesId = core.GenerateUniqueID()
					err := PerformerBases{}.Create(tx, &PerformerBases{ID: firstPerformerBasesId, Name: "Default", Sort: 0, CreatedAt: &createdAt, Status: true})
					if err != nil {
						core.LogErr(err)
						return err
					}
				}
				// 获取指定文件集关联的演员集
				filesRelatedPerformerBasesDataList, err := FilesRelatedPerformerBases{}.ListByFilesBasesID(tx, firstFilesBasesId)
				if err != nil {
					core.LogErr(err)
					return err
				}
				// 如果没有关联的演员集
				if len(*filesRelatedPerformerBasesDataList) == 0 {
					// 创建关联记录
					filesRelatedPerformerBasesRecords := []FilesRelatedPerformerBases{
						{ID: core.GenerateUniqueID(), FilesBasesID: firstFilesBasesId, PerformerBasesID: firstPerformerBasesId, Main: true},
					}
					err := FilesRelatedPerformerBases{}.Creates(tx, &filesRelatedPerformerBasesRecords)
					if err != nil {
						core.LogErr(err)
						return err
					}
				}
				return nil
			},
		},
		{
			ID: "update_performer_keywords",
			Migrate: func(tx *gorm.DB) error {
				// 查询所有 performer 记录
				var performers []Performer
				if err := tx.Find(&performers).Error; err != nil {
					core.LogErr(err)
					return err
				}

				for _, p := range performers {
					// 拼接 name + aliasName 的拼音首字母
					nameInitials := utils.PinyinInitials(p.Name)
					aliasInitials := utils.PinyinInitials(p.AliasName)
					keywords := nameInitials + aliasInitials

					// 更新 keywords 字段
					if err := tx.Model(&p).Update("KeyWords", keywords).Error; err != nil {
						core.LogErr(err)
						return err
					}
				}

				return nil
			},
		},
		{
			ID: "update_resources_keywords",
			Migrate: func(tx *gorm.DB) error {
				// 查询所有 performer 记录
				var resources []Resources
				if err := tx.Find(&resources).Error; err != nil {
					core.LogErr(err)
					return err
				}

				for _, p := range resources {
					//  Title 首字母
					keywords := utils.PinyinInitials(p.Title)
					// 更新 keywords 字段
					if err := tx.Model(&p).Update("KeyWords", keywords).Error; err != nil {
						core.LogErr(err)
						return err
					}
				}

				return nil
			},
		},
		{
			ID: "update_tag_keywords",
			Migrate: func(tx *gorm.DB) error {
				// 查询所有 performer 记录
				var tags []Tag
				if err := tx.Find(&tags).Error; err != nil {
					core.LogErr(err)
					return err
				}

				for _, p := range tags {
					//  Title 首字母
					keywords := utils.PinyinInitials(p.Name)
					// 更新 keywords 字段
					if err := tx.Model(&p).Update("KeyWords", keywords).Error; err != nil {
						core.LogErr(err)
						return err
					}
				}

				return nil
			},
		},
		{
			ID: "scraper",
			Migrate: func(tx *gorm.DB) error {
				err := tx.AutoMigrate(
					&FilesBasesSetting{},
					&Performer{},
					&Resources{},
				)
				if err != nil {
					core.LogErr(err)
					return err
				}
				return nil
			},
		},
		{
			ID: "resources_score",
			Migrate: func(tx *gorm.DB) error {
				err := tx.AutoMigrate(
					&Resources{},
				)
				if err != nil {
					core.LogErr(err)
					return err
				}
				return nil
			},
		},
		{
			ID: "filesBasesSetting_add_ScraperPerformerJsonData",
			Migrate: func(tx *gorm.DB) error {
				err := tx.AutoMigrate(
					&FilesBasesSetting{},
				)
				if err != nil {
					core.LogErr(err)
					return err
				}
				return nil
			},
		},
		{
			ID: "cronJobs",
			Migrate: func(tx *gorm.DB) error {
				err := tx.AutoMigrate(
					&CronJobs{},
				)
				if err != nil {
					core.LogErr(err)
					return err
				}
				return nil
			},
		},
		{
			ID: "resource_pinToTop",
			Migrate: func(tx *gorm.DB) error {
				err := tx.AutoMigrate(
					&Resources{},
				)
				if err != nil {
					core.LogErr(err)
					return err
				}
				return nil
			},
		},
		{
			ID: "tvbox_recommend",
			Migrate: func(tx *gorm.DB) error {
				err := tx.AutoMigrate(&TvboxRecommend{})
				if err != nil {
					core.LogErr(err)
					return err
				}
				return nil
			},
		},
		{
			ID: "video_fingerprint",
			Migrate: func(tx *gorm.DB) error {
				err := tx.AutoMigrate(&VideoFingerprint{})
				if err != nil {
					core.LogErr(err)
					return err
				}
				return nil
			},
		},
		{
			ID: "auto_backup_state",
			Migrate: func(tx *gorm.DB) error {
				err := tx.AutoMigrate(&AutoBackupState{})
				if err != nil {
					core.LogErr(err)
					return err
				}
				_, err = AutoBackupState{}.Ensure(tx)
				if err != nil {
					core.LogErr(err)
					return err
				}
				return nil
			},
		},
		{
			ID: "video_fingerprint_hash_string",
			Migrate: func(tx *gorm.DB) error {
				err := tx.AutoMigrate(&VideoFingerprint{})
				if err != nil {
					core.LogErr(err)
					return err
				}
				return nil
			},
		},
		{
			ID: "resources_drama_series_duration",
			Migrate: func(tx *gorm.DB) error {
				err := tx.AutoMigrate(&ResourcesDramaSeries{})
				if err != nil {
					core.LogErr(err)
					return err
				}
				return nil
			},
		},
		{
			ID: "ai_auto_tagging",
			Migrate: func(tx *gorm.DB) error {
				err := tx.AutoMigrate(&Tag{}, &AiTagSetting{}, &AiTagEnabledFilesBases{}, &AiTagAnalysisRecord{})
				if err != nil {
					core.LogErr(err)
					return err
				}
				return tx.Model(&Tag{}).Where("aiEnabled IS NULL").Update("aiEnabled", true).Error
			},
		},
		{
			ID: "cron_auto_append_summary",
			Migrate: func(tx *gorm.DB) error {
				if tx.Migrator().HasColumn(&CronJobs{}, "LastExecSummary") {
					return nil
				}
				return tx.Migrator().AddColumn(&CronJobs{}, "LastExecSummary")
			},
		},
		{
			ID: "video_metadata_collection",
			Migrate: func(tx *gorm.DB) error {
				if err := tx.AutoMigrate(
					&CronJobs{},
					&ResourcesVideoMetadata{},
					&VideoMetadataSetting{},
					&VideoMetadataSettingFilesBases{},
					&VideoMetadataBatchTask{},
					&VideoMetadataBatchTaskFilesBases{},
					&CronJobsFilesBases{},
				); err != nil {
					core.LogErr(err)
					return err
				}
				if err := tx.Exec(`
					INSERT INTO cron_jobs_files_bases (cron_jobs_id, files_bases_id)
					SELECT id, filesBases_id FROM cronJobs
					WHERE filesBases_id <> ''
					  AND NOT EXISTS (
						SELECT 1 FROM cron_jobs_files_bases scope
						WHERE scope.cron_jobs_id = cronJobs.id
						  AND scope.files_bases_id = cronJobs.filesBases_id
					  )
				`).Error; err != nil {
					return err
				}
				if err := tx.Model(&CronJobs{}).
					Where("scope_mode IS NULL OR scope_mode = ''").
					Update("scope_mode", VideoMetadataScopeSelected).Error; err != nil {
					return err
				}
				_, err := (VideoMetadataSetting{}).Ensure(tx)
				return err
			},
		},
		{
			ID: "video_transcode_queue",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&VideoTranscodeTask{})
			},
		},
		{
			ID: "video_transcode_source_metadata",
			Migrate: func(tx *gorm.DB) error {
				// video_transcode_queue 已在旧版本执行过，新增源视频快照字段必须使用
				// 独立迁移 ID，才能为现有数据库补齐列。
				return tx.AutoMigrate(&VideoTranscodeTask{})
			},
		},
		{
			ID: "video_transcode_output_metadata",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&VideoTranscodeTask{})
			},
		},
		{
			ID: "video_transcode_task_schema_v2",
			Migrate: func(tx *gorm.DB) error {
				// 开发阶段曾有数据库只执行了初始队列迁移。使用新的迁移 ID
				// 再次按最终模型补齐所有源/输出媒体快照列，避免旧迁移记录跳过补列。
				return tx.AutoMigrate(&VideoTranscodeTask{})
			},
		},
		{
			ID: "search_favorites",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&SearchFavorite{})
			},
		},
		{
			ID: "performer_tags",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&PerformerTagClass{}, &PerformerTag{}, &PerformersTags{})
			},
		},
		{
			ID: "search_favorites_remove_name",
			Migrate: func(tx *gorm.DB) error {
				if tx.Migrator().HasIndex(&SearchFavorite{}, "idx_search_favorite_library_name") {
					if err := tx.Migrator().DropIndex(&SearchFavorite{}, "idx_search_favorite_library_name"); err != nil {
						return err
					}
				}
				if tx.Migrator().HasColumn(&SearchFavorite{}, "name") {
					if err := tx.Migrator().DropColumn(&SearchFavorite{}, "name"); err != nil {
						return err
					}
				}
				if tx.Migrator().HasColumn(&SearchFavorite{}, "auto_name") {
					return tx.Migrator().DropColumn(&SearchFavorite{}, "auto_name")
				}
				return nil
			},
		},
		{
			ID: "video_transcode_edit_plan_v1",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&VideoTranscodeTask{})
			},
		},
		{
			ID: "video_metadata_failure_management_schema_v1",
			Migrate: func(tx *gorm.DB) error {
				return migrateVideoMetadataFailureManagementSchema(tx)
			},
		},
		{
			ID: "resource_subtitle_schema_v1",
			Migrate: func(tx *gorm.DB) error {
				return migrateResourceSubtitleSchema(tx)
			},
		},
		{ID: "video_moments_previews_v1", Migrate: func(tx *gorm.DB) error {
			return tx.AutoMigrate(&VideoMoment{}, &VideoPreview{}, &VideoPreviewSetting{})
		}},
		{ID: "resource_play_daily_v1", Migrate: func(tx *gorm.DB) error { return tx.AutoMigrate(&ResourcePlayDaily{}) }},
		{ID: "shared_library_config_v1", Migrate: func(tx *gorm.DB) error { return tx.AutoMigrate(&SharedLibraryConfig{}, &LibraryConfigFollow{}) }},
		{ID: "shared_library_config_snapshot_v1", Migrate: func(tx *gorm.DB) error { return tx.AutoMigrate(&LibraryConfigFollow{}) }},
		{ID: "resource_association_groups_v1", Migrate: func(tx *gorm.DB) error { return tx.AutoMigrate(&Resources{}) }},
		{ID: "video_metadata_exclusion_rules_v1", Migrate: func(tx *gorm.DB) error { return tx.AutoMigrate(&VideoMetadataSetting{}, &ResourcesDramaSeries{}) }},
		{ID: "resource_group_names_v1", Migrate: func(tx *gorm.DB) error { return tx.AutoMigrate(&ResourceGroupName{}) }},
	})
	errMigrate := m.Migrate()
	if errMigrate != nil {
		core.LogErr(errMigrate)
	}
	return errMigrate
}

// migrateVideoMetadataFailureManagementSchema 只补齐表结构，不扫描或修改历史资源数据。
func migrateVideoMetadataFailureManagementSchema(tx *gorm.DB) error {
	return tx.AutoMigrate(&ResourcesDramaSeries{}, &ResourcesVideoMetadata{})
}

// migrateResourceSubtitleSchema 只增加资源副标题字段，不改写历史资源内容。
func migrateResourceSubtitleSchema(tx *gorm.DB) error {
	return tx.AutoMigrate(&Resources{})
}
