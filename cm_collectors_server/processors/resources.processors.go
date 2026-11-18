package processors

import (
	"cm_collectors_server/core"
	"cm_collectors_server/datatype"
	"cm_collectors_server/errorMessage"
	"cm_collectors_server/models"
	"cm_collectors_server/utils"
	"fmt"
	"log"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"gorm.io/gorm"
)

type Resources struct {
	DB *gorm.DB `json:"-"`
}

func (accountProcessor Resources) DataList(par *datatype.ReqParam_ResourcesList) (*[]models.Resources, int64, error) {
	dataList, total, err := models.Resources{}.DataList(accountProcessor.database(), par)
	if err == nil && mayCollectMetadata(accountProcessor.database()) {
		// 是否补齐当前页由统一视频信息采集设置控制，接口不等待后台 FFprobe。
		VideoMetadata{}.TriggerForResources(dataList)
	}
	return dataList, total, err
}

func (accountProcessor Resources) FileSizeStats(par *datatype.ReqParam_ResourceFileSizeStats) (*datatype.ResourceFileSizeStats, error) {
	return (models.Resources{}).FileSizeStats(accountProcessor.database(), par, CurrentVideoMetadataVersion)
}

// 获取随机的指定数量的记录
func (accountProcessor Resources) DataListCasualView(filesBasesId string, quantity int) (*[]models.Resources, error) {
	dataList, err := models.Resources{}.DataListCasualView(accountProcessor.database(), filesBasesId, quantity)
	if err == nil && mayCollectMetadata(accountProcessor.database()) {
		VideoMetadata{}.TriggerForResources(dataList)
	}
	return dataList, err
}

// 获取指定数量的历史记录
func (accountProcessor Resources) DataListHistory(filesBasesId string, quantity int) (*[]models.Resources, error) {
	dataList, err := models.Resources{}.DataListHistory(accountProcessor.database(), filesBasesId, quantity)
	if err == nil && mayCollectMetadata(accountProcessor.database()) {
		VideoMetadata{}.TriggerForResources(dataList)
	}
	return dataList, err
}

// 获取指定数量的最热记录
func (accountProcessor Resources) DataListHot(filesBasesId string, quantity int) (*[]models.Resources, error) {
	dataList, err := models.Resources{}.DataListHot(accountProcessor.database(), filesBasesId, quantity)
	if err == nil && mayCollectMetadata(accountProcessor.database()) {
		VideoMetadata{}.TriggerForResources(dataList)
	}
	return dataList, err
}
func (accountProcessor Resources) DataListByIds(ids []string) (*[]models.Resources, error) {
	return models.Resources{}.DataListByIds(accountProcessor.database(), ids)
}

func (accountProcessor Resources) DataListAll(page, limit int) (*[]models.Resources, error) {
	return models.Resources{}.DataListAll(accountProcessor.database(), page, limit)
}

func (accountProcessor Resources) DataListAllSearch(searchText string, page, limit int) (*[]models.Resources, int64, error) {
	return models.Resources{}.DataListAllSearch(accountProcessor.database(), searchText, page, limit)
}

func (accountProcessor Resources) DataCountByPerformerId(filesBasesId, performerId string) (int64, error) {
	return models.Resources{}.DataCountByPerformerId(accountProcessor.database(), filesBasesId, performerId)
}

func (accountProcessor Resources) CoverPosterSlcByFilesBasesID_DB(db *gorm.DB, filesBases_id string) ([]string, error) {
	return models.Resources{}.CoverPosterSlcByFilesBasesID(db, filesBases_id)
}

// 获取所有删除所有文件的资源
func (t Resources) DataListDeletedResource(filesBasesIds []string) (*[]models.Resources, error) {
	// 根据文件库ID获取关联的剧集资源信息
	dramaSeriesWithResourceSlc, err := ResourcesDramaSeries{}.DataLisWithResourcetByFilesBasesIds(filesBasesIds)
	if err != nil {
		return nil, err
	}
	// 按资源ID分组整理剧集资源信息
	resourceMap := map[string][]models.DramaSeriesWithResource{}
	for _, item := range *dramaSeriesWithResourceSlc {
		// 判断map是否存在，不存在这创建
		if resourceMap[item.ResourcesID] == nil {
			resourceMap[item.ResourcesID] = []models.DramaSeriesWithResource{}
		}
		resourceMap[item.ResourcesID] = append(resourceMap[item.ResourcesID], item)
	}
	// 查找已删除的资源ID（对应的所有文件都不存在的资源）
	deletedResourceIDS := []string{}
	for resourceID, dswrSlc := range resourceMap {
		//遍历dswrSlc  判断里面的src的文件是否存在，如果都不存在，则写入deletedResourceIDS
		exist := false
		for _, item := range dswrSlc {
			if utils.FileExists(item.Src) {
				exist = true
				break
			}
		}
		if !exist {
			deletedResourceIDS = append(deletedResourceIDS, resourceID)
		}
	}
	// 根据已删除的资源ID获取对应的资源详情
	return t.DataListByIds(deletedResourceIDS)
}

func (accountProcessor Resources) Info(id string) (*models.Resources, error) {
	info, err := models.Resources{}.Info(accountProcessor.database(), id)
	if err == nil && info.ID == "" || err == gorm.ErrRecordNotFound {
		err = errorMessage.Err_Resources_Not_Found
		return info, err
	}
	return info, nil
}

func (accountProcessor Resources) SampleImages(id, imagePath string) ([]string, error) {
	var decodedImagePath = ""
	var err error
	if imagePath != "" {
		decodedImagePath, err = url.QueryUnescape(imagePath)
		if err != nil {
			return []string{}, err
		}
	}

	firstDramaSeries, err := ResourcesDramaSeries{}.FirstInfoByResourcesID(id)
	if err != nil {
		return []string{}, err
	}
	if firstDramaSeries.Src == "" || !utils.FileExists(firstDramaSeries.Src) {
		return []string{}, nil
	}

	fullImagesPath := utils.GetDirPathFromFilePath(firstDramaSeries.Src)
	if decodedImagePath != "" {
		fullImagesPath, err = utils.MediaPath(fullImagesPath, decodedImagePath)
		if err != nil {
			return nil, err
		}
	}
	imagePaths, err := utils.GetFilesByExtensions([]string{fullImagesPath}, utils.FileImageExtensions, false)
	newImagePaths := make([]string, len(imagePaths))
	for i, imagePath := range imagePaths {
		//获取去掉folderPath的文件名
		newImagePaths[i] = utils.TrimBasePath(filepath.Clean(imagePath), filepath.Clean(fullImagesPath))
	}
	return newImagePaths, nil
}
func (accountProcessor Resources) SampleImageBytes(id, imagePath string) (string, []byte, error) {
	decodedImagePath, err := url.QueryUnescape(imagePath)
	if err != nil {
		return "", nil, err
	}
	cleanPath := utils.SanitizePath(decodedImagePath)
	firstDramaSeries, err := ResourcesDramaSeries{}.FirstInfoByResourcesID(id)
	if err != nil {
		return "", nil, err
	}
	if firstDramaSeries.Src == "" || !utils.FileExists(firstDramaSeries.Src) {
		return "", nil, fmt.Errorf("图片不存在")
	}
	folderPath := utils.GetDirPathFromFilePath(firstDramaSeries.Src)
	fullImagePath, err := utils.MediaPath(folderPath, decodedImagePath)
	if err != nil {
		return "", nil, err
	}
	ext := utils.FileExt(cleanPath)
	allowed := false
	for _, imageExt := range utils.FileImageExtensions {
		if strings.EqualFold(ext, imageExt) {
			allowed = true
			break
		}
	}
	if !allowed {
		return "", nil, fmt.Errorf("仅允许读取图片")
	}
	imageBytes, err := utils.ReadFile(fullImagePath)
	return ext, imageBytes, err
}

func (t Resources) CreateResource(par *datatype.ReqParam_Resource) (*models.Resources, error) {
	dbs := t.database()
	var id string
	err := dbs.Transaction(func(tx *gorm.DB) error {
		var err error
		id, err = t.Create(tx, par)
		if err != nil {
			return err
		}
		return t.SetResources(tx, id, par, true)
	})
	if err != nil {
		return nil, err
	}
	AutoBackup{}.RecordResourceChanges(1)
	info, err := t.Info(id)
	if err == nil {
		// 新建资源成功后按统一视频信息设置让新分集进入后台采集队列。
		VideoMetadata{}.TriggerForResource(info)
	}
	return committedResourceResult(info, err)
}

func (t Resources) UpdateResource(par *datatype.ReqParam_Resource, setResourcesDramaSeries bool) (*models.Resources, error) {
	dbs := t.database()
	var id string
	err := dbs.Transaction(func(tx *gorm.DB) error {
		var err error
		id, err = t.Update(tx, par)
		if err != nil {
			return err
		}
		return t.SetResources(tx, id, par, setResourcesDramaSeries)
	})
	if err != nil {
		return nil, err
	}
	AutoBackup{}.RecordResourceChanges(1)
	info, err := t.Info(id)
	if err == nil {
		// 修改资源可能新增分集或变更路径；已有时长保留，完整元数据在这里后台补齐。
		VideoMetadata{}.TriggerForResource(info)
	}
	return committedResourceResult(info, err)
}
func (t Resources) UpdateResourcePerformer(resourceID string, performers []string) (*models.Resources, error) {
	db := t.database()
	err := ResourcesPerformers{}.SetResourcesPerformers(db, resourceID, performers)
	if err != nil {
		return nil, err
	}
	AutoBackup{}.RecordResourceChanges(1)
	return t.Info(resourceID)
}
func (t Resources) UpdateResourceTag(resourceID string, tags []string) (*models.Resources, error) {
	dbs := t.database()
	err := ResourcesTags{}.SetResourcesTag(dbs, resourceID, tags)
	if err != nil {
		return nil, err
	}
	AutoBackup{}.RecordResourceChanges(1)
	return t.Info(resourceID)
}

// BatchSetPerformer 批量设置资源的演员
// 该方法会为多个资源批量更新演员，保留已存在的表演者关系，仅添加新的表演者关系
// 参数:
//   - resourceIds: 资源ID列表，指定需要更新表演者关系的资源
//   - performersIds: 表演者ID列表，指定要关联到资源的表演者
//
// 返回值:
//   - error: 操作成功时返回nil，失败时返回错误信息
func (t Resources) BatchSetPerformer(resourceIds, performersIds []string) error {
	db := t.database()
	err := db.Transaction(func(tx *gorm.DB) error {
		// 遍历每个资源ID，处理其表演者关系
		for _, resourceId := range resourceIds {
			rpList, err := ResourcesPerformers{}.ListByResourceID_DB(tx, resourceId)
			if err != nil {
				return err
			}
			// 计算需要新增的表演者ID列表
			newPerformersIds := []string{}
			for _, performerId := range performersIds {
				has := false
				// 检查当前演员是否已经存在
				for _, rp := range *rpList {
					if rp.PerformerID == performerId {
						has = true
						break
					}
				}
				// 如果当前演员不存在，则将其添加到新演员列表中
				if !has {
					newPerformersIds = append(newPerformersIds, performerId)
				}
			}
			// 如果有需要新增的表演者关系，则执行添加操作
			if len(newPerformersIds) > 0 {
				err := ResourcesPerformers{}.handleAdds(tx, newPerformersIds, resourceId)
				if err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err == nil {
		AutoBackup{}.RecordResourceChanges(uniqueStringCount(resourceIds))
	}
	return err
}
func (t Resources) BatchSetTag(mode string, resourceIDS, tags []string) error {
	db := t.database()
	err := db.Transaction(func(tx *gorm.DB) error {
		for _, resourceId := range resourceIDS {

			if mode == "remove" {
				list, err := ResourcesTags{}.ListByResourceID(tx, resourceId)
				if err != nil {
					return err
				}
				deleteIds := []string{}
				for _, tagId := range tags {
					for _, v := range *list {
						if v.TagID == tagId {
							deleteIds = append(deleteIds, v.ID)
						}
					}
				}
				dataMap, err := utils.SliceToMap(*list, "ID")
				if err != nil {
					return err
				}
				err = ResourcesTags{}.handleDeletes(tx, dataMap, deleteIds)
				if err != nil {
					return err
				}
			} else {
				// 获取当前资源已有的标签ID
				tagIds, err := ResourcesTags{}.GetTagIdsByResourceID(tx, resourceId)
				if err != nil {
					return err
				}
				// 计算需要添加的标签ID（在tags中但不在tagIds中的标签）
				addIds := utils.ArrayDifference(tags, tagIds)
				// 执行添加操作
				err = ResourcesTags{}.handleAdds(tx, addIds, resourceId)
				if err != nil {
					return err
				}
			}

		}
		return nil
	})
	if err == nil {
		AutoBackup{}.RecordResourceChanges(uniqueStringCount(resourceIDS))
	}
	return err
}
func (t Resources) BatchSetStars(resourceIDS []string, stars int) error {
	if len(resourceIDS) == 0 {
		return errorMessage.Err_Resources_ID_Empty
	}
	if stars < 0 || stars > 5 {
		return fmt.Errorf("stars must be between 0 and 5")
	}
	err := t.database().Model(&models.Resources{}).Where("id IN ?", resourceIDS).Update("stars", stars).Error
	if err == nil {
		AutoBackup{}.RecordResourceChanges(uniqueStringCount(resourceIDS))
	}
	return err
}
func (t Resources) PinToTop(resourceId string, pinToTopStatus bool) error {
	var pinToTopValue int64
	if pinToTopStatus {
		pinToTopValue = core.NowTimeStampMilli()
	}
	db := t.database()
	resourceModels := models.Resources{
		ID:       resourceId,
		PinToTop: pinToTopValue,
	}
	err := models.Resources{}.Update(db, &resourceModels, []string{"PinToTop"})
	if err == nil {
		AutoBackup{}.RecordResourceChanges(1)
	}
	return err
}

func (accountProcessor Resources) SwapAddTime(resourceID, otherResourceID string) error {
	err := (models.Resources{}).SwapAddTime(accountProcessor.database(), resourceID, otherResourceID)
	if err == nil {
		AutoBackup{}.RecordResourceChanges(2)
	}
	return err
}
func (t Resources) DeleteResource(resourceId string) error {
	info, err := t.Info(resourceId)
	if err != nil {
		return err
	}
	db := t.database()
	var momentIDs []string
	err = func() error {
		resourceMomentWriteMutex.Lock()
		defer resourceMomentWriteMutex.Unlock()
		return db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(&models.VideoMoment{}).Where("resource_id = ?", resourceId).Pluck("id", &momentIDs).Error; err != nil {
				return err
			}
			if err := deleteDiscardableVideoTranscodeTasksByResourceIDs(tx, []string{resourceId}); err != nil {
				return err
			}
			err := ResourcesDirectors{}.DeleteByResourcesID(tx, resourceId)
			if err != nil {
				return err
			}
			err = ResourcesPerformers{}.DeleteByResourcesID(tx, resourceId)
			if err != nil {
				return err
			}
			err = ResourcesTags{}.DeleteByResourcesID(tx, resourceId)
			if err != nil {
				return err
			}
			vfM := models.VideoFingerprint{}
			err = vfM.DeleteByResourcesID(tx, resourceId)
			if err != nil {
				return err
			}
			err = ResourcesDramaSeries{}.DeleteByResourcesID(tx, resourceId)
			if err != nil {
				return err
			}
			err = t.DeleteById(tx, resourceId)
			if err != nil {
				return err
			}
			t.DeleteResourcePhoto(info.FilesBasesID, info.CoverPoster)
			return nil
		})
	}()
	if err == nil {
		if cleanupErr := deleteMomentCovers(momentIDs); cleanupErr != nil {
			log.Printf("资源已删除，清理片段封面失败: %v", cleanupErr)
		}
	}
	return err
}

func (t Resources) DeleteByFilesBasesID(db *gorm.DB, filesBases_id string, coverPosterSlc []string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var resourceIDs []string
		if err := tx.Model(&models.Resources{}).
			Where("filesBases_id = ?", filesBases_id).
			Pluck("id", &resourceIDs).Error; err != nil {
			return err
		}
		if err := deleteDiscardableVideoTranscodeTasksByResourceIDs(tx, resourceIDs); err != nil {
			return err
		}
		vfM := models.VideoFingerprint{}
		err := vfM.DeleteByFilesBasesID(tx, filesBases_id)
		if err != nil {
			return err
		}
		err = models.ResourcesPerformers{}.DeleteByFilesBasesID(tx, filesBases_id)
		if err != nil {
			return err
		}
		err = models.ResourcesDirectors{}.DeleteByFilesBasesID(tx, filesBases_id)
		if err != nil {
			return err
		}
		err = models.ResourcesTags{}.DeleteByFilesBasesID(tx, filesBases_id)
		if err != nil {
			return err
		}
		err = models.ResourcesDramaSeries{}.DeleteByFilesBasesID(tx, filesBases_id)
		if err != nil {
			return err
		}
		err = models.Resources{}.DeleteByFilesBasesID(tx, filesBases_id)
		if err != nil {
			return err
		}
		for _, coverPoster := range coverPosterSlc {
			t.DeleteResourcePhoto(filesBases_id, coverPoster)
		}
		return nil
	})
}

func (accountProcessor Resources) SetResources(db *gorm.DB, resourceID string, par *datatype.ReqParam_Resource, setResourcesDramaSeries bool) error {
	return db.Transaction(func(tx *gorm.DB) error {
		err := ResourcesPerformers{}.SetResourcesPerformers(tx, resourceID, par.Performers)
		if err != nil {
			return err
		}
		err = ResourcesDirectors{}.SetResourcesDirectors(tx, resourceID, par.Directors)
		if err != nil {
			return err
		}
		err = ResourcesTags{}.SetResourcesTag(tx, resourceID, par.Tags)
		if err != nil {
			return err
		}
		if setResourcesDramaSeries {
			err = ResourcesDramaSeries{}.SetResourcesDramaSeries(tx, resourceID, par.DramaSeries)
			if err != nil {
				return err
			}
		} else {
			// 即使旧客户端没有提交分集，也要按资源当前类型和文件库校准指纹归属。
			// 这里只处理指纹，不修改原有分集。
			err = (models.VideoFingerprint{}).SyncForResource(
				tx,
				resourceID,
				par.Resource.FilesBasesID,
				par.Resource.Mode,
				core.GenerateUniqueID,
			)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (accountProcessor Resources) UpdateResourcePlay(resourceInfo *models.Resources, lastPlayFile string) error {
	db := accountProcessor.database()
	return db.Transaction(func(tx *gorm.DB) error {
		err := models.RecordResourcePlay(tx, resourceInfo.ID, lastPlayFile, core.TimeNow())
		if err != nil {
			return err
		}
		tagIds := []string{}
		for _, tag := range resourceInfo.Tags {
			tagIds = append(tagIds, tag.ID)
		}
		err = Tag{DB: accountProcessor.database()}.UpdateHot(tx, tagIds)
		if err != nil {
			return err
		}
		return nil
	})
}

func (accountProcessor Resources) SaveResourcePhoto(par *datatype.ReqParam_Resource) (string, error) {
	if par.PhotoBase64 == "" || par.Resource.FilesBasesID == "" {
		return "", nil // 如果没有图片数据或PerformerBasesID，则不处理
	}
	// 生成唯一的图片名称
	photoName := fmt.Sprintf("%s.jpg", core.GenerateUniqueID())
	filePath := path.Join(core.Config.System.FilePath, "resCoverPoster", par.Resource.FilesBasesID, photoName)

	// 将Base64图片保存为文件
	err := utils.SaveBase64AsImage(par.PhotoBase64, filePath, true)
	if err != nil {
		return "", errorMessage.WrapError(errorMessage.Err_Resources_Save_Photo_Failed, err)
	}
	return photoName, nil
}
func (accountProcessor Resources) DeleteResourcePhoto(filesBasesID, photoName string) error {
	if photoName == "" {
		return nil // 如果没有旧图片，则不处理
	}
	filePath := path.Join(core.Config.System.FilePath, "resCoverPoster", filesBasesID, photoName)
	err := os.Remove(filePath)
	if err != nil && !os.IsNotExist(err) {
		return errorMessage.WrapError(errorMessage.Err_Resources_Delete_Photo_Failed, err)
	}
	return nil
}

func (t Resources) Create(tx *gorm.DB, par *datatype.ReqParam_Resource) (string, error) {
	id := core.GenerateUniqueID()
	coverPoster, err := t.SaveResourcePhoto(par)
	if err != nil {
		return "", err
	}
	var issuingDate datatype.CustomDate
	issuingDate.SetValue(par.Resource.IssuingDate)
	var createdAt datatype.CustomTime
	createdAt.SetValue(core.TimeNow())
	title := strings.TrimSpace(par.Resource.Title)
	resourcesModels := models.Resources{
		ID:                id,
		FilesBasesID:      par.Resource.FilesBasesID,
		Title:             title,
		Subtitle:          strings.TrimSpace(par.Resource.Subtitle),
		KeyWords:          utils.PinyinInitials(title),
		IssueNumber:       par.Resource.IssueNumber,
		Mode:              par.Resource.Mode,
		CoverPoster:       coverPoster,
		CoverPosterMode:   par.Resource.CoverPosterMode,
		CoverPosterWidth:  par.Resource.CoverPosterWidth,
		CoverPosterHeight: par.Resource.CoverPosterHeight,
		IssuingDate:       &issuingDate,
		Country:           par.Resource.Country,
		Definition:        par.Resource.Definition,
		Stars:             par.Resource.Stars,
		Score:             par.Resource.Score,
		Abstract:          par.Resource.Abstract,
		CreatedAt:         &createdAt,
		Status:            true,
	}
	if par.Resource.LastScraperUpdateTime != nil {
		resourcesModels.LastScraperUpdateTime = par.Resource.LastScraperUpdateTime
	}
	return id, resourcesModels.Create(tx, &resourcesModels)
}

func (t Resources) Update(db *gorm.DB, par *datatype.ReqParam_Resource) (string, error) {
	id := par.Resource.ID
	if id == "" {
		return "", errorMessage.Err_Resources_ID_Empty
	}
	info, err := t.Info(id)
	if err != nil {
		return "", err
	}
	coverPoster, err := t.SaveResourcePhoto(par)
	if err != nil {
		return "", err
	}
	var issuingDate datatype.CustomDate
	issuingDate.SetValue(par.Resource.IssuingDate)
	title := strings.TrimSpace(par.Resource.Title)
	resourcesModels := models.Resources{
		ID:                id,
		FilesBasesID:      par.Resource.FilesBasesID,
		Title:             title,
		Subtitle:          strings.TrimSpace(par.Resource.Subtitle),
		KeyWords:          utils.PinyinInitials(title),
		IssueNumber:       par.Resource.IssueNumber,
		Mode:              par.Resource.Mode,
		CoverPosterMode:   par.Resource.CoverPosterMode,
		CoverPosterWidth:  par.Resource.CoverPosterWidth,
		CoverPosterHeight: par.Resource.CoverPosterHeight,
		IssuingDate:       &issuingDate,
		Country:           par.Resource.Country,
		Definition:        par.Resource.Definition,
		Stars:             par.Resource.Stars,
		Score:             par.Resource.Score,
		Abstract:          par.Resource.Abstract,
	}
	fieldsToUpdate := []string{
		"filesBases_id",
		"title",
		"subtitle",
		"keyWords",
		"issueNumber",
		"mode",
		"coverPosterMode",
		"coverPosterWidth",
		"coverPosterHeight",
		"issuingDate",
		"country",
		"definition",
		"stars",
		"score",
		"abstract",
	}
	if coverPoster != "" {
		resourcesModels.CoverPoster = coverPoster
		t.DeleteResourcePhoto(info.FilesBasesID, info.CoverPoster)
		fieldsToUpdate = append(fieldsToUpdate, "coverPoster")
	}
	if par.Resource.LastScraperUpdateTime != nil {
		resourcesModels.LastScraperUpdateTime = par.Resource.LastScraperUpdateTime
		fieldsToUpdate = append(fieldsToUpdate, "lastScraperUpdateTime")
	}
	return id, resourcesModels.Update(db, &resourcesModels, fieldsToUpdate)
}

func (t Resources) DeleteById(db *gorm.DB, id string) error {
	return models.Resources{}.DeleteById(db, id)
}

func uniqueStringCount(values []string) int {
	seen := map[string]struct{}{}
	for _, value := range values {
		if value == "" {
			continue
		}
		seen[value] = struct{}{}
	}
	return len(seen)
}

// A failed read after a committed write must not be confused with a failed write.
// Other callers still receive the original error through Unwrap; import can report
// a saved-with-warning result without inviting an unnecessary retry.
type resourceCommittedError struct{ cause error }

func (e *resourceCommittedError) Error() string { return e.cause.Error() }
func (e *resourceCommittedError) Unwrap() error { return e.cause }
func committedResourceResult(info *models.Resources, err error) (*models.Resources, error) {
	if err != nil {
		return info, &resourceCommittedError{cause: err}
	}
	return info, nil
}
