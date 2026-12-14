package processors

import (
	"cm_collectors_server/core"
	"cm_collectors_server/datatype"
	"cm_collectors_server/errorMessage"
	"cm_collectors_server/models"
	"cm_collectors_server/utils"
	"encoding/json"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type FilesBases struct {
	DB *gorm.DB `json:"-"`
}

func (accountProcessor FilesBases) DataList() (*[]models.FilesBases, error) {
	return models.FilesBases{}.DataList(accountProcessor.database())
}
func (accountProcessor FilesBases) DataListByIds(ids []string) (*[]models.FilesBases, error) {
	return models.FilesBases{}.DataListByIds(accountProcessor.database(), ids)
}
func (accountProcessor FilesBases) InfoById(id string) (*models.FilesBases, error) {
	return models.FilesBases{}.Info(accountProcessor.database(), id)
}

func (accountProcessor FilesBases) InfoDetailsById(id string) (*models.FilesBasesDetails, error) {
	info, err := models.FilesBases{}.InfoDetails(accountProcessor.database(), id)
	if err != nil {
		return nil, err
	}
	info.FilesBasesSetting.ConfigJsonData, err = models.EffectiveLibraryConfig(accountProcessor.database(), id, "display", info.FilesBasesSetting.ConfigJsonData)
	return info, err
}

func (accountProcessor FilesBases) GetMainPerformerBasesId(filesBasesID string) (string, error) {
	relatedPerformerBasesSlc, err := models.FilesRelatedPerformerBases{}.ListByFilesBasesID(accountProcessor.database(), filesBasesID)
	if err != nil {
		return "", err
	}
	mainID := ""
	for _, v := range *relatedPerformerBasesSlc {
		if v.Main {
			mainID = v.PerformerBasesID
			break
		}
	}
	return mainID, nil
}
func (accountProcessor FilesBases) SetConfigById(id, config, configType string) error {
	filesBasesSettingModels := models.FilesBasesSetting{
		FilesBasesID: id,
	}
	updateFields := []string{}
	switch configType {
	case "filesBases":
		filesBasesSettingModels.ConfigJsonData = config
		updateFields = append(updateFields, "config_json_data")
	case "importScanDisk":
		filesBasesSettingModels.ScanDiskJsonData = config
		updateFields = append(updateFields, "scan_disk_json_data")
	case "importNfo":
		filesBasesSettingModels.NfoJsonData = config
		updateFields = append(updateFields, "nfo_json_data")
	case "importSimple":
		filesBasesSettingModels.SimpleJsonData = config
		updateFields = append(updateFields, "simple_json_data")
	case "scraper":
		filesBasesSettingModels.ScraperJsonData = config
		updateFields = append(updateFields, "scraper_json_data")
	default:
		return nil
	}
	return models.FilesBasesSetting{}.Update(accountProcessor.database(), id, &filesBasesSettingModels, updateFields)
}
func (t FilesBases) ConfigById(id, configType string) (string, error) {
	filesBasesSettingInfo, err := models.FilesBasesSetting{}.InfoByFilesBasesID(t.database(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if scope := models.ScopeOf(t.database()); scope != nil && scope.Restricted {
				return "", nil
			}
			err := models.FilesBasesSetting{}.CreateNull(t.database(), id)
			if err == nil {
				return t.ConfigById(id, configType)
			}
		}
		return "", err
	}
	switch configType {
	case "filesBases":
		return models.EffectiveLibraryConfig(t.database(), id, "display", filesBasesSettingInfo.ConfigJsonData)
	case "importScanDisk":
		return models.EffectiveLibraryConfig(t.database(), id, "import", filesBasesSettingInfo.ScanDiskJsonData)
	case "importNfo":
		return filesBasesSettingInfo.NfoJsonData, nil
	case "importSimple":
		return filesBasesSettingInfo.SimpleJsonData, nil
	case "scraper":
		return models.EffectiveLibraryConfig(t.database(), id, "scraper", filesBasesSettingInfo.ScraperJsonData)
	case "scraperPerformer":
		return filesBasesSettingInfo.ScraperPerformerJsonData, nil
	default:
		return models.EffectiveLibraryConfig(t.database(), id, "display", filesBasesSettingInfo.ConfigJsonData)
	}
}

// 获取FilesBases配置信息
func (t FilesBases) Config_FilesBases(id string) (datatype.Config_FilesBases, error) {
	var config datatype.Config_FilesBases
	jsonConfig, err := t.ConfigById(id, "filesBases")
	if err != nil {
		return config, err
	}
	if jsonConfig == "" {
		return config, nil
	}

	err = json.Unmarshal([]byte(jsonConfig), &config)
	if err != nil {
		return config, err
	}
	return config, nil
}

// 获取FilesBases配置信息
func (t FilesBases) Config_ScanDisk(id string) (datatype.Config_ScanDisk, error) {
	var config datatype.Config_ScanDisk
	jsonConfig, err := t.ConfigById(id, "importScanDisk")
	if err != nil {
		return config, err
	}
	if jsonConfig == "" {
		return config, errorMessage.Err_No_Config_ScanDisk
	}
	err = json.Unmarshal([]byte(jsonConfig), &config)
	if err != nil {
		return config, err
	}
	return config, nil
}

// 获取FilesBases配置信息
func (t FilesBases) Config_Scraper(id string) (datatype.Config_Scraper, error) {
	var config datatype.Config_Scraper
	jsonConfig, err := t.ConfigById(id, "scraper")
	if err != nil {
		return config, err
	}
	if jsonConfig == "" {
		return config, errorMessage.Err_No_Config_Scraper
	}
	err = json.Unmarshal([]byte(jsonConfig), &config)
	if err != nil {
		return config, err
	}
	return config, nil
}

// 获取FilesBases配置信息
func (t FilesBases) Config_ScraperPerformer(id string) (datatype.Config_ScraperPerformer, error) {
	var config datatype.Config_ScraperPerformer
	jsonConfig, err := t.ConfigById(id, "scraperPerformer")
	if err != nil {
		return config, err
	}
	if jsonConfig == "" {
		return config, errorMessage.Err_No_Config_ScraperPerformer
	}
	err = json.Unmarshal([]byte(jsonConfig), &config)
	if err != nil {
		return config, err
	}
	return config, nil
}

// 设置FilesBases信息
func (t FilesBases) SetFilesBases(par *datatype.ReqParam_SetFilesBases) error {
	db := t.database()
	return db.Transaction(func(tx *gorm.DB) error {
		if err := t.updateFilesBasesInfo(tx, par); err != nil {
			return err
		}
		if err := t.updateFilesBasesSetting(tx, par.ID, par.Config); err != nil {
			return err
		}
		if err := t.syncPerformerBasesRelations(tx, par); err != nil {
			return err
		}
		return nil
	})
}

// 更新FilesBases信息
func (accountProcessor FilesBases) updateFilesBasesInfo(tx *gorm.DB, par *datatype.ReqParam_SetFilesBases) error {
	filesBasesModel := models.FilesBases{
		ID:     par.ID,
		Name:   par.Info.Name,
		Sort:   par.Info.Sort,
		Status: par.Info.Status,
	}
	return filesBasesModel.Update(tx, &filesBasesModel, []string{"name", "sort", "status"})
}

// 更新config配置信息
func (accountProcessor FilesBases) updateFilesBasesSetting(tx *gorm.DB, filesBasesID, config string) error {
	settingModel := models.FilesBasesSetting{
		ConfigJsonData: config,
	}
	return settingModel.Update(tx, filesBasesID, &settingModel, []string{"config_json_data"})
}
func (accountProcessor FilesBases) ClearFilesBasesConfig(tx *gorm.DB, filesBasesID string, fields []datatype.Config_Field) error {
	settingModel := models.FilesBasesSetting{}
	updateFields := []string{}
	for _, field := range fields {
		switch field {
		case datatype.Config_Field_FilesBases:
			settingModel.ConfigJsonData = ""
		case datatype.Config_Field_ScanDisk:
			settingModel.ScanDiskJsonData = ""
		case datatype.Config_Field_Scraper:
			settingModel.ScraperJsonData = ""
		case datatype.Config_Field_ScraperPerformer:
			settingModel.ScraperPerformerJsonData = ""
		}
		updateFields = append(updateFields, string(field))
	}
	return settingModel.Update(tx, filesBasesID, &settingModel, updateFields)
}

// 同步演员集关联关系
func (t FilesBases) syncPerformerBasesRelations(tx *gorm.DB, par *datatype.ReqParam_SetFilesBases) error {
	existingList, err := models.FilesRelatedPerformerBases{}.ListByFilesBasesID(tx, par.ID)
	if err != nil {
		return err
	}

	existingMap := make(map[string]models.FilesRelatedPerformerBases)
	existingIDs := make([]string, 0, len(*existingList))

	for _, item := range *existingList {
		existingIDs = append(existingIDs, item.PerformerBasesID)
		existingMap[item.PerformerBasesID] = item
	}

	toUpdate, toDelete, toAdd := utils.ArrayIntersectDiff(existingIDs, par.RelatedPerformerBases)

	if err := t.handleUpdates(tx, existingMap, toUpdate, par.MainPerformerBasesId); err != nil {
		return err
	}
	if err := t.handleDeletes(tx, existingMap, toDelete); err != nil {
		return err
	}
	if err := t.handleAdds(tx, toAdd, par.ID, par.MainPerformerBasesId); err != nil {
		return err
	}

	return nil
}

// 处理需要更新的关联记录
func (accountProcessor FilesBases) handleUpdates(tx *gorm.DB, existingMap map[string]models.FilesRelatedPerformerBases, toUpdate []string, mainPerformerID string) error {
	for _, id := range toUpdate {
		item := existingMap[id]
		isCurrentMain := item.Main
		shouldSetMain := item.PerformerBasesID == mainPerformerID

		if isCurrentMain == shouldSetMain {
			continue
		}

		updateModel := models.FilesRelatedPerformerBases{
			ID:               item.ID,
			Main:             shouldSetMain,
			PerformerBasesID: id,
		}

		if err := updateModel.Update(tx, &updateModel, []string{"main", "performerBases_id"}); err != nil {
			return err
		}
	}
	return nil
}

// 删除不再存在的关联
func (accountProcessor FilesBases) handleDeletes(tx *gorm.DB, existingMap map[string]models.FilesRelatedPerformerBases, toDelete []string) error {
	if len(toDelete) > 0 {
		ids := make([]string, len(toDelete))
		for i, id := range toDelete {
			ids[i] = existingMap[id].ID
		}
		return models.FilesRelatedPerformerBases{}.DeleteIDS(tx, ids)
	}
	return nil
}

// 新增新的关联
func (accountProcessor FilesBases) handleAdds(tx *gorm.DB, toAdd []string, filesBasesID string, mainPerformerID string) error {
	if len(toAdd) == 0 {
		return nil
	}
	var newRecords []models.FilesRelatedPerformerBases
	for _, id := range toAdd {
		newRecords = append(newRecords, models.FilesRelatedPerformerBases{
			ID:               core.GenerateUniqueID(),
			FilesBasesID:     filesBasesID,
			PerformerBasesID: id,
			Main:             id == mainPerformerID,
		})
	}

	return models.FilesRelatedPerformerBases{}.Creates(tx, &newRecords)
}

func (accountProcessor FilesBases) Sort(par []datatype.FilesBasesSort) error {
	db := accountProcessor.database()
	return db.Transaction(func(tx *gorm.DB) error {
		if len(par) == 0 {
			return nil
		}
		for _, v := range par {
			filesBasesModels := models.FilesBases{
				ID:   v.ID,
				Sort: v.Sort,
			}
			err := filesBasesModels.Update(tx, &filesBasesModels, []string{"sort"})
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (accountProcessor FilesBases) GetTotal() (int64, error) {
	return models.FilesBases{}.GetTotal(accountProcessor.database())
}

func (t FilesBases) Create(name, mainPerformerBasesId string, relatedPerformerBasesIds []string, followModules ...string) (string, error) {
	db := t.database()
	id := core.GenerateUniqueID()
	tagTotal, err := t.GetTotal()
	if err != nil {
		return id, err
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		createdAt := datatype.CustomTime(core.TimeNow())
		filesBaseModels := models.FilesBases{
			ID:        id,
			Name:      name,
			Sort:      int(tagTotal) + 1,
			CreatedAt: &createdAt,
			Status:    true,
		}
		err := filesBaseModels.Create(tx, &filesBaseModels)
		if err != nil {
			return err
		}
		err = models.FilesBasesSetting{}.CreateNull(tx, id)
		if err != nil {
			return err
		}
		for _, module := range followModules {
			state, err := models.SharedConfigStatus(tx, id, module)
			if err != nil {
				return err
			}
			if err := FollowSharedLibraryConfig(tx, id, module, true, state.Revision); err != nil {
				return err
			}
		}
		filesRelatedPerformerBasesModelsSlc := []models.FilesRelatedPerformerBases{}
		if len(relatedPerformerBasesIds) > 0 {
			for _, performerBasesID := range relatedPerformerBasesIds {
				main := false
				if performerBasesID == mainPerformerBasesId {
					main = true
				}
				relatedModels := models.FilesRelatedPerformerBases{
					ID:               core.GenerateUniqueID(),
					FilesBasesID:     id,
					PerformerBasesID: performerBasesID,
					Main:             main,
				}
				filesRelatedPerformerBasesModelsSlc = append(filesRelatedPerformerBasesModelsSlc, relatedModels)
			}
		} else {
			filesRelatedPerformerBasesModelsSlc = append(filesRelatedPerformerBasesModelsSlc, models.FilesRelatedPerformerBases{
				ID:               core.GenerateUniqueID(),
				FilesBasesID:     id,
				PerformerBasesID: mainPerformerBasesId,
				Main:             true,
			})
		}
		err = models.FilesRelatedPerformerBases{}.Creates(tx, &filesRelatedPerformerBasesModelsSlc)
		if err != nil {
			return err
		}
		return nil
	})
	return id, err
}

// DeleteByID 真实删除文件库。
// 删除文件库是高风险操作，因此这里不复用“清空数据库”逻辑：
// 1. 先确认该文件库下没有资源记录，有资源时直接拒绝删除。
// 2. 再在同一个事务里清理只属于该文件库的配置、标签分类、定时任务和演员库关联。
// 3. 最后 Unscoped 删除 filesBases 主记录，确保对用户来说是真正删除而不是软删除。
func (accountProcessor FilesBases) DeleteByID(id string) error {
	db := accountProcessor.database()
	return db.Transaction(func(tx *gorm.DB) error {
		// 资源是文件库最核心的数据。只要还有资源，就不能删除文件库入口，
		// 否则资源、封面、分集、演员关联等数据都会失去可达的文件库上下文。
		resourceTotal, err := models.Resources{}.CountByFilesBasesID(tx, id)
		if err != nil {
			return err
		}
		if resourceTotal > 0 {
			return fmt.Errorf("文件库中还有 %d 条资源记录，无法删除", resourceTotal)
		}

		// 文件库为空时，下面这些表只保存该库的附属配置或关联关系。
		// 它们需要和主记录一起在事务内删除，避免出现“文件库已删但配置残留”的半完成状态。
		databaseTool := DatabaseTool{}
		if err := databaseTool.clear_tagClass(tx, &models.FilesBases{ID: id}); err != nil {
			return err
		}
		if err := (models.CronJobs{}).DeleteByFilesBasesID(tx, id); err != nil {
			return err
		}
		if err := (models.VideoMetadataSettingFilesBases{}).DeleteByFilesBasesID(tx, id); err != nil {
			return err
		}
		if err := tx.Unscoped().Where("files_bases_id = ?", id).
			Delete(&models.VideoMetadataBatchTaskFilesBases{}).Error; err != nil {
			return err
		}
		if err := (models.FilesRelatedPerformerBases{}).DeleteByFilesBasesID(tx, id); err != nil {
			return err
		}
		if err := (models.FilesBasesSetting{}).DeleteByFilesBasesID(tx, id); err != nil {
			return err
		}
		if err := tx.Where("filesBases_id = ?", id).Delete(&models.ResourceGroupName{}).Error; err != nil {
			return err
		}
		if err := (models.SearchFavorite{}).DeleteByFilesBasesID(tx, id); err != nil {
			return err
		}
		// 最后删除主表记录。前面的清理都成功后才走到这里，事务失败会整体回滚。
		return (models.FilesBases{}).DeleteByID(tx, id)
	})
}
