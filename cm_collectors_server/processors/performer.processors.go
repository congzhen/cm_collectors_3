package processors

import (
	"cm_collectors_server/core"
	"cm_collectors_server/datatype"
	"cm_collectors_server/errorMessage"
	"cm_collectors_server/models"
	"cm_collectors_server/utils"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path"
	"sort"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Performer struct {
	DB *gorm.DB `json:"-"`
}

type PerformerExpand struct {
	PerformerInfo models.Performer `json:"performerInfo"`
	PhotoBase64   string           `json:"photoBase64"`
}

func (accountProcessor Performer) BasicList(performerBasesIds []string, careerPerformer, careerDirector bool) (*[]models.PerformerBasic, error) {
	return models.Performer{}.BasicList(accountProcessor.database(), performerBasesIds, careerPerformer, careerDirector)
}

func (accountProcessor Performer) DataList(performerBasesId string, fetchCount bool, page, limit int, search, star, cup, charIndex, sortMode, countFilesBasesId string, tagIDs []string, tagMatchMode string) (*[]models.Performer, int64, error) {
	return models.Performer{}.DataList(accountProcessor.database(), performerBasesId, fetchCount, page, limit, search, star, cup, charIndex, sortMode, countFilesBasesId, models.PerformerListTagFilter{TagIDs: tagIDs, MatchMode: tagMatchMode})
}

// DataListByIds 根据提供的演员ID列表获取演员数据列表
//
// 该函数通过调用模型层的DataListByIds方法从数据库中查询指定ID的演员信息，
// 并可根据ordered参数决定是否按照传入的ID顺序对结果进行排序。
//
// 参数:
//
//	ids []string : 需要查询的演员ID列表
//	ordered bool : 是否按照传入的ID顺序对结果进行排序，true表示需要排序，false表示不需要排序
//
// 返回值:
//
//	*[]models.Performer : 查询到的演员数据列表指针
//	error : 查询过程中发生的错误信息，如果没有错误则为nil
func (accountProcessor Performer) DataListByIds(ids []string, ordered bool) (*[]models.Performer, error) {
	dataList, err := models.Performer{}.DataListByIds(accountProcessor.database(), ids)
	if err != nil {
		return nil, err
	}
	if !ordered {
		return dataList, nil
	}
	//根据ids的顺序排序
	idToIndex := make(map[string]int)
	for i, id := range ids {
		idToIndex[id] = i
	}

	sort.Slice(*dataList, func(i, j int) bool {
		return idToIndex[(*dataList)[i].ID] < idToIndex[(*dataList)[j].ID]
	})

	return dataList, nil
}

func (accountProcessor Performer) ListTopPreferredPerformers(preferredIds []string, mainPerformerBasesId string, shieldNoPerformerPhoto bool, limit int, countFilesBasesId string, options ...models.SidebarPerformerOptions) (*[]models.Performer, error) {
	return models.Performer{}.ListTopPreferredPerformers(accountProcessor.database(), preferredIds, mainPerformerBasesId, shieldNoPerformerPhoto, limit, countFilesBasesId, options...)
}
func (accountProcessor Performer) SearchScraperFilter(performerBasesId, lastScraperUpdateTime, createdAt, hasPhoto string) (*[]models.PerformerBasic, error) {
	return models.Performer{}.SearchScraperFilter(accountProcessor.database(), performerBasesId, lastScraperUpdateTime, createdAt, hasPhoto)
}
func (accountProcessor Performer) PhotosByPerformerBasesId_DB(db *gorm.DB, performerBasesId string) ([]string, error) {
	return models.Performer{}.PhotosByPerformerBasesId_DB(db, performerBasesId)
}

func (accountProcessor Performer) InfoByName(performerBasesID, name string, searchAliasName bool) (*models.Performer, error) {
	info, err := models.Performer{}.InfoByName(accountProcessor.database(), performerBasesID, name, searchAliasName)
	if err != nil && err == gorm.ErrRecordNotFound {
		err = errorMessage.Err_performer_Not_Found
	}
	return info, err
}
func (t Performer) InfoByID(id string) (*models.Performer, error) {
	return t.InfoByID_DB(t.database(), id)
}
func (accountProcessor Performer) InfoByID_DB(db *gorm.DB, id string) (*models.Performer, error) {
	info, err := models.Performer{}.InfoByID(db, id)
	if err != nil && err == gorm.ErrRecordNotFound {
		err = errorMessage.Err_performer_Not_Found
	}
	return info, err
}

// PerformerInfoByNameNotFoundCreate 在资源导入时按演员名称匹配演员。
//
// 匹配规则：
//  1. 先在当前文件库的主演员库中查找。
//  2. 主演员库不存在时，再查找当前文件库关联的其它演员库。
//  3. 所有关联演员库都不存在时，才在主演员库中新建演员。
//
// 这样可以避免同一个文件库关联的多个演员库中，因为导入资源而重复创建同名演员。
func (t Performer) PerformerInfoByNameNotFoundCreate(filesBasesId, name, photoBase64 string) (*models.Performer, error) {
	return t.performerInfoForImport(filesBasesId, name, photoBase64, true, true)
}

func (t Performer) performerInfoForImport(filesBasesId, name, photoBase64 string, matchAlias, autoCreate bool) (*models.Performer, error) {
	relatedPerformerBases, err := models.FilesRelatedPerformerBases{}.ListByFilesBasesID(t.database(), filesBasesId)
	if err != nil {
		return nil, err
	}

	// 生成导入时的演员库搜索顺序：主演员库优先，关联演员库随后。
	mainPerformerBasesId, searchPerformerBasesIds := t.performerBasesSearchOrderForImport(*relatedPerformerBases)

	for _, performerBasesId := range searchPerformerBasesIds {
		info, err := t.InfoByName(performerBasesId, name, matchAlias)
		if err == nil {
			return info, nil
		}
		if err != errorMessage.Err_performer_Not_Found {
			return nil, err
		}
	}

	if mainPerformerBasesId == "" || !autoCreate {
		return nil, errorMessage.Err_performer_Not_Found
	}

	// 只有主库和子库都匹配不到时，才回落到主演员库创建新演员。
	par := datatype.ReqParam_PerformerData{
		Performer: datatype.ReqParam_Performer{
			PerformerBasesID: mainPerformerBasesId,
			Name:             name,
			CareerPerformer:  true,
		},
	}
	if photoBase64 != "" {
		par.PhotoBase64 = photoBase64
	}
	return t.Create(&par)
}

// performerBasesSearchOrderForImport 返回导入资源时要查询的演员库顺序。
//
// 返回值中的 mainPerformerBasesId 用于后续兜底创建演员；searchPerformerBasesIds
// 则保证主库排在第一位，其它关联库保持原关联顺序。
func (accountProcessor Performer) performerBasesSearchOrderForImport(relatedPerformerBases []models.FilesRelatedPerformerBases) (string, []string) {
	mainPerformerBasesId := ""
	for _, related := range relatedPerformerBases {
		if related.Main {
			mainPerformerBasesId = related.PerformerBasesID
			break
		}
	}

	searchPerformerBasesIds := make([]string, 0, len(relatedPerformerBases))
	if mainPerformerBasesId != "" {
		searchPerformerBasesIds = append(searchPerformerBasesIds, mainPerformerBasesId)
	}
	for _, related := range relatedPerformerBases {
		if related.PerformerBasesID != mainPerformerBasesId {
			searchPerformerBasesIds = append(searchPerformerBasesIds, related.PerformerBasesID)
		}
	}

	return mainPerformerBasesId, searchPerformerBasesIds
}

func (accountProcessor Performer) RecycleBin(performerBasesId string) (*[]models.Performer, error) {
	return models.Performer{}.RecycleBin(accountProcessor.database(), performerBasesId)
}

// 判断演员图片是否存在
func (accountProcessor Performer) PerformerPhotoExists(performerBasesID, photoName string) bool {
	filePath := path.Join(core.Config.System.FilePath, "performerFace", performerBasesID, photoName)
	_, err := os.Stat(filePath)
	return err == nil
}

// getPerformerPhoto 获取演员图片 base64
func (accountProcessor Performer) GetPerformerPhoto(performerBasesID, photoName string) (string, error) {
	if photoName == "" {
		return "", nil // 如果没有图片名称，则返回空
	}
	filePath := path.Join(core.Config.System.FilePath, "performerFace", performerBasesID, photoName)
	file, err := os.Open(filePath)
	defer file.Close()
	if err != nil {
		return "", err
	}
	// 读取文件内容
	fileInfo, err := file.Stat()
	if err != nil {
		return "", err
	}

	buffer := make([]byte, fileInfo.Size())
	_, err = file.Read(buffer)
	if err != nil {
		return "", err
	}
	base64Str := base64.StdEncoding.EncodeToString(buffer)
	return "data:image/jpeg;base64," + base64Str, nil
}

// SavePerformerPhoto 保存或更新表演者的图片
func (t Performer) SavePerformerPhoto(par *datatype.ReqParam_PerformerData) (string, error) {
	return t._savePerformerPhoto(par.Performer.PerformerBasesID, par.PhotoBase64)
}
func (accountProcessor Performer) _savePerformerPhoto(performerBasesID, photoBase64 string) (string, error) {
	if photoBase64 == "" || performerBasesID == "" {
		return "", nil // 如果没有图片数据或PerformerBasesID，则不处理
	}
	// 生成唯一的图片名称
	photoName := fmt.Sprintf("%s.jpg", core.GenerateUniqueID())
	filePath := path.Join(core.Config.System.FilePath, "performerFace", performerBasesID, photoName)
	// 将Base64图片保存为文件
	err := utils.SaveBase64AsImage(photoBase64, filePath, true)
	if err != nil {
		return "", errorMessage.WrapError(errorMessage.Err_performer_Save_Photo_Failed, err)
	}
	return photoName, nil
}

// replacePhoto 供同包内的独立头像源复用；新文件和数据库均保存成功后才删除旧文件。
func (t Performer) replacePhoto(info models.Performer, photoBase64 string, overwrite bool) error {
	if info.Photo != "" && !overwrite {
		return errors.New("演员已有头像，未允许覆盖")
	}
	newPhotoName, err := t._savePerformerPhoto(info.PerformerBasesID, photoBase64)
	if err != nil {
		return err
	}
	if newPhotoName == "" {
		return errors.New("头像数据为空")
	}
	if err := (models.Performer{}).Update(t.database(), &models.Performer{ID: info.ID, Photo: newPhotoName}, []string{"photo"}); err != nil {
		_ = t.DeletePerformerPhoto(info.PerformerBasesID, newPhotoName)
		return err
	}
	if info.Photo != "" {
		_ = t.DeletePerformerPhoto(info.PerformerBasesID, info.Photo)
	}
	return nil
}

// MovePerformerPhoto 迁移表演者图片到新的目录
func (accountProcessor Performer) MovePerformerPhoto(oldPerformerBasesID, newPerformerBasesID, photoName string) error {
	if photoName == "" {
		return nil // 如果没有图片名称，则不处理
	}
	oldPath := path.Join(core.Config.System.FilePath, "performerFace", oldPerformerBasesID, photoName)
	newPath := path.Join(core.Config.System.FilePath, "performerFace", newPerformerBasesID, photoName)
	return utils.MoveFile(oldPath, newPath)
}

// DeletePerformerPhoto 删除旧的表演者图片
func (accountProcessor Performer) DeletePerformerPhoto(performerBasesID, photoName string) error {
	if photoName == "" {
		return nil // 如果没有旧图片，则不处理
	}
	oldFilePath := path.Join(core.Config.System.FilePath, "performerFace", performerBasesID, photoName)
	err := os.Remove(oldFilePath)
	if err != nil && !os.IsNotExist(err) {
		return errorMessage.WrapError(errorMessage.Err_performer_Delete_Photo_Failed, err)
	}
	return nil
}

// Create 创建新的表演者数据
func (t Performer) Create(par *datatype.ReqParam_PerformerData) (*models.Performer, error) {
	db := t.database()
	if err := validatePerformerTagIDs(db, par.Performer.PerformerBasesID, par.TagIDs); err != nil {
		return nil, err
	}
	// 保存图片
	photoName, err := t.SavePerformerPhoto(par)
	if err != nil {
		return nil, err
	}

	createdAt := datatype.CustomTime(core.TimeNow())
	id := core.GenerateUniqueID()

	name := strings.TrimSpace(par.Performer.Name)
	aliasName := strings.TrimSpace(par.Performer.AliasName)
	performerModels := models.Performer{
		ID:               id,
		PerformerBasesID: par.Performer.PerformerBasesID,
		Name:             name,
		AliasName:        aliasName,
		KeyWords:         utils.PinyinInitials(name + aliasName),
		Birthday:         par.Performer.Birthday,
		Nationality:      par.Performer.Nationality,
		CareerPerformer:  &par.Performer.CareerPerformer,
		CareerDirector:   &par.Performer.CareerDirector,
		Photo:            photoName,
		Introduction:     par.Performer.Introduction,
		Cup:              par.Performer.Cup,
		Bust:             par.Performer.Bust,
		Hip:              par.Performer.Hip,
		Waist:            par.Performer.Waist,
		Stars:            par.Performer.Stars,
		RetreatStatus:    par.Performer.RetreatStatus,
		CreatedAt:        &createdAt,
		Status:           par.Performer.Status,
	}

	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := validatePerformerTagIDs(tx, performerModels.PerformerBasesID, par.TagIDs); err != nil {
			return err
		}
		if err := performerModels.Create(tx, &performerModels); err != nil {
			return err
		}
		return models.PerformersTags{}.Set(tx, performerModels.ID, par.TagIDs)
	}); err != nil {
		return nil, err
	}
	return t.InfoByID(performerModels.ID)
}

func (t Performer) CreateByModelsPerformer_DB(db *gorm.DB, info *models.Performer, PhotoBase64 string) error {
	// 保存图片
	photoName, err := t._savePerformerPhoto(info.PerformerBasesID, PhotoBase64)
	if err != nil {
		return err
	}
	createdAt := datatype.CustomTime(core.TimeNow())
	info.CreatedAt = &createdAt
	info.Photo = photoName
	err = info.Create(db, info)
	if err != nil {
		return err
	}
	return nil
}

func (t Performer) UpdatePerformerStatus(id string, status bool) error {
	return models.Performer{}.Update(t.database(), &models.Performer{ID: id, Status: status}, []string{"status"})
}

type PerformerBatchResult struct {
	Updated int64 `json:"updated"`
}

func normalizePerformerIDs(ids []string) []string {
	result := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

func (accountProcessor Performer) BatchSetStars(ids []string, stars int) (*PerformerBatchResult, error) {
	if stars < 0 || stars > 5 {
		return nil, errors.New("演员评星必须在 0 到 5 之间")
	}
	ids = normalizePerformerIDs(ids)
	if len(ids) == 0 {
		return nil, errors.New("请选择演员")
	}
	result := accountProcessor.database().Model(&models.Performer{}).Where("id IN ? AND status = ?", ids, true).Update("stars", stars)
	if result.Error != nil {
		return nil, result.Error
	}
	return &PerformerBatchResult{Updated: result.RowsAffected}, nil
}

func (accountProcessor Performer) BatchUpdateStatus(ids []string, status bool) (*PerformerBatchResult, error) {
	ids = normalizePerformerIDs(ids)
	if len(ids) == 0 {
		return nil, errors.New("请选择演员")
	}
	result := accountProcessor.database().Model(&models.Performer{}).Where("id IN ?", ids).Update("status", status)
	if result.Error != nil {
		return nil, result.Error
	}
	return &PerformerBatchResult{Updated: result.RowsAffected}, nil
}

func (accountProcessor Performer) BatchSetTags(ids, tagIDs []string, performerBasesID, mode string) (*PerformerBatchResult, error) {
	ids = normalizePerformerIDs(ids)
	tagIDs = normalizePerformerIDs(tagIDs)
	if len(ids) == 0 {
		return nil, errors.New("请选择演员")
	}
	if mode != "add" && mode != "remove" && mode != "replace" {
		return nil, errors.New("不支持的演员标签操作")
	}
	if mode != "replace" && len(tagIDs) == 0 {
		return nil, errors.New("请选择演员标签")
	}
	db := accountProcessor.database()
	var performerCount int64
	if err := db.Model(&models.Performer{}).
		Where("id IN ? AND performerBases_id = ? AND status = ?", ids, performerBasesID, true).
		Count(&performerCount).Error; err != nil {
		return nil, err
	}
	if performerCount != int64(len(ids)) {
		return nil, errors.New("所选演员已变化或不属于当前演员集，请刷新后重试")
	}
	if err := validatePerformerTagIDs(db, performerBasesID, tagIDs); err != nil {
		return nil, err
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		switch mode {
		case "remove":
			return tx.Where("performer_id IN ? AND performer_tag_id IN ?", ids, tagIDs).Delete(&models.PerformersTags{}).Error
		case "replace":
			if err := tx.Where("performer_id IN ?", ids).Delete(&models.PerformersTags{}).Error; err != nil {
				return err
			}
		}
		if len(tagIDs) == 0 {
			return nil
		}
		relations := make([]models.PerformersTags, 0, len(ids)*len(tagIDs))
		for _, performerID := range ids {
			for _, tagID := range tagIDs {
				relations = append(relations, models.PerformersTags{PerformerID: performerID, PerformerTagID: tagID})
			}
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&relations).Error
	})
	if err != nil {
		return nil, err
	}
	return &PerformerBatchResult{Updated: int64(len(ids))}, nil
}

func (t Performer) BatchMigrate(ids []string, performerBasesID string) (*PerformerBatchResult, error) {
	ids = normalizePerformerIDs(ids)
	if len(ids) == 0 {
		return nil, errors.New("请选择演员")
	}
	db := t.database()
	var targetCount int64
	if err := db.Model(&models.PerformerBases{}).Where("id = ? AND status = ?", performerBasesID, true).Count(&targetCount).Error; err != nil {
		return nil, err
	}
	if targetCount == 0 {
		return nil, errors.New("目标演员集不存在或已停用")
	}
	var performers []models.Performer
	if err := db.Where("id IN ? AND status = ?", ids, true).Find(&performers).Error; err != nil {
		return nil, err
	}
	if len(performers) != len(ids) {
		return nil, errors.New("所选演员已变化，请刷新后重试")
	}
	for _, performer := range performers {
		if performer.PerformerBasesID == performerBasesID {
			return nil, errors.New("目标演员集不能与当前演员集相同")
		}
	}

	type movedPhoto struct{ oldBaseID, photo string }
	moved := make([]movedPhoto, 0, len(performers))
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("performer_id IN ?", ids).Delete(&models.PerformersTags{}).Error; err != nil {
			return err
		}
		createdAt := datatype.CustomTime(core.TimeNow())
		if err := tx.Model(&models.Performer{}).Where("id IN ?", ids).Updates(map[string]any{
			"performerBases_id": performerBasesID,
			"addTime":           &createdAt,
		}).Error; err != nil {
			return err
		}
		for _, performer := range performers {
			if performer.Photo == "" {
				continue
			}
			if err := t.MovePerformerPhoto(performer.PerformerBasesID, performerBasesID, performer.Photo); err != nil {
				for i := len(moved) - 1; i >= 0; i-- {
					_ = t.MovePerformerPhoto(performerBasesID, moved[i].oldBaseID, moved[i].photo)
				}
				return err
			}
			moved = append(moved, movedPhoto{oldBaseID: performer.PerformerBasesID, photo: performer.Photo})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &PerformerBatchResult{Updated: int64(len(ids))}, nil
}

// Update 更新表演者数据
func (t Performer) Update(par *datatype.ReqParam_PerformerData) (*models.Performer, error) {
	db := t.database()
	if err := validatePerformerTagIDs(db, par.Performer.PerformerBasesID, par.TagIDs); err != nil {
		return nil, err
	}
	// 保存新图片
	newPhotoName, err := t.SavePerformerPhoto(par)
	if err != nil {
		return nil, err
	}

	// 删除旧图片
	if newPhotoName != "" {
		t.DeletePerformerPhoto(par.Performer.PerformerBasesID, par.Performer.Photo)
	}

	name := strings.TrimSpace(par.Performer.Name)
	aliasName := strings.TrimSpace(par.Performer.AliasName)
	performerModels := models.Performer{
		ID:               par.Performer.ID,
		PerformerBasesID: par.Performer.PerformerBasesID,
		Name:             name,
		AliasName:        aliasName,
		KeyWords:         utils.PinyinInitials(name + aliasName),
		Birthday:         par.Performer.Birthday,
		Nationality:      par.Performer.Nationality,
		CareerPerformer:  &par.Performer.CareerPerformer,
		CareerDirector:   &par.Performer.CareerDirector,
		Introduction:     par.Performer.Introduction,
		Cup:              par.Performer.Cup,
		Bust:             par.Performer.Bust,
		Hip:              par.Performer.Hip,
		Waist:            par.Performer.Waist,
		Stars:            par.Performer.Stars,
		RetreatStatus:    par.Performer.RetreatStatus,
		Status:           par.Performer.Status,
	}
	fieldsToUpdate := []string{
		"performerBases_id",
		"name",
		"aliasName",
		"keyWords",
		"birthday",
		"nationality",
		"careerDirector",
		"careerPerformer",
		"introduction",
		"cup",
		"bust",
		"waist",
		"hip",
		"stars",
		"retreatStatus",
		"status",
	}

	// 更新图片字段
	if newPhotoName != "" {
		performerModels.Photo = newPhotoName
		fieldsToUpdate = append(fieldsToUpdate, "photo")
	}

	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := validatePerformerTagIDs(tx, performerModels.PerformerBasesID, par.TagIDs); err != nil {
			return err
		}
		if err := performerModels.Update(tx, &performerModels, fieldsToUpdate); err != nil {
			return err
		}
		return models.PerformersTags{}.Set(tx, performerModels.ID, par.TagIDs)
	}); err != nil {
		return nil, err
	}
	return t.InfoByID(performerModels.ID)
}

func (t Performer) CreateScraperByModels(id string, dataModels models.Performer, perforomerPhotoBase64 string) error {
	if perforomerPhotoBase64 != "" {
		// 保存图片
		photoName, err := t._savePerformerPhoto(dataModels.PerformerBasesID, perforomerPhotoBase64)
		if err != nil {
			return err
		}
		dataModels.Photo = photoName
	}
	db := t.database()
	createdAt := datatype.CustomTime(core.TimeNow())
	dataModels.ID = id
	dataModels.KeyWords = utils.PinyinInitials(dataModels.Name + dataModels.AliasName)
	dataModels.CreatedAt = &createdAt
	dataModels.Status = true
	lastScraperUpdateTime := datatype.CustomDate{}
	lastScraperUpdateTime.SetValue(core.TimeNow())
	dataModels.LastScraperUpdateTime = &lastScraperUpdateTime
	return dataModels.Create(db, &dataModels)
}

// UpdateScraperByModels 根据抓取的数据更新演员信息
//
// 该函数支持两种更新模式：
// 1. 更新模式(E_PerformerUpdateOperate_Update)：仅当原字段为空时才更新
// 2. 覆盖模式(E_PerformerUpdateOperate_Cover)：强制更新所有字段
//
// 参数:
//   - id: 演员ID
//   - dataModels: 包含新演员数据的模型
//   - perforomerPhotoBase64: 演员照片的base64编码字符串
//   - updateOperate: 更新操作类型，决定更新策略
//
// 返回值:
//   - error: 更新过程中发生的错误，如果没有错误则为nil
func (t Performer) UpdateScraperByModels(id string, dataModels models.Performer, perforomerPhotoBase64 string, updateOperate datatype.E_ScraperOperate) error {
	dataModels.ID = id
	info, err := t.InfoByID(id)
	if err != nil {
		return err
	}
	dataModels.KeyWords = utils.PinyinInitials(dataModels.Name + dataModels.AliasName)
	var fieldsToUpdate []string

	// 定义所有可能需要更新的字段
	allFields := []struct {
		fieldName string
		isEmpty   func(models.Performer) bool
	}{
		{"name", func(p models.Performer) bool { return p.Name == "" }},
		{"aliasName", func(p models.Performer) bool { return p.AliasName == "" }},
		{"birthday", func(p models.Performer) bool { return p.Birthday == "" }},
		{"nationality", func(p models.Performer) bool { return p.Nationality == "" }},
		{"introduction", func(p models.Performer) bool { return p.Introduction == "" }},
		{"cup", func(p models.Performer) bool { return p.Cup == "" }},
		{"bust", func(p models.Performer) bool { return p.Bust == "" }},
		{"hip", func(p models.Performer) bool { return p.Hip == "" }},
		{"waist", func(p models.Performer) bool { return p.Waist == "" }},
	}

	if updateOperate == datatype.E_PerformerUpdateOperate_Update {
		// 在更新模式下，只更新空白字段
		updateKeyWords := false
		for _, f := range allFields {
			// 检查现有记录中的字段是否为空
			switch f.fieldName {
			case "name":
				if info.Name == "" && dataModels.Name != "" {
					fieldsToUpdate = append(fieldsToUpdate, f.fieldName)
					updateKeyWords = true
				}
			case "aliasName":
				if info.AliasName == "" && dataModels.AliasName != "" {
					fieldsToUpdate = append(fieldsToUpdate, f.fieldName)
					updateKeyWords = true
				}
			default:
				// 对于其他字段，只在当前值为空且新值非空时更新
				if f.isEmpty(*info) {
					fieldsToUpdate = append(fieldsToUpdate, f.fieldName)
				}
			}
		}

		if updateKeyWords {
			fieldsToUpdate = append(fieldsToUpdate, "keyWords")
		}

		// 处理照片更新
		if perforomerPhotoBase64 != "" {
			needToUpdatePhoto := false
			if info.Photo == "" {
				// 如果当前没有照片，直接更新
				needToUpdatePhoto = true
			} else if !t.PerformerPhotoExists(info.PerformerBasesID, info.Photo) {
				// 如果当前有照片但文件不存在，也更新
				needToUpdatePhoto = true
			}

			if needToUpdatePhoto {
				photoID, err := t._savePerformerPhoto(info.PerformerBasesID, perforomerPhotoBase64)
				if err == nil { // 保存成功时才更新photo字段
					dataModels.Photo = photoID
					fieldsToUpdate = append(fieldsToUpdate, "photo")
				}
			}
		}
	} else {
		// 在替换模式下，更新所有字段
		for _, f := range allFields {
			fieldsToUpdate = append(fieldsToUpdate, f.fieldName)
		}
		fieldsToUpdate = append(fieldsToUpdate, "keyWords")

		// 处理照片更新
		if perforomerPhotoBase64 != "" {
			// 在替换模式下，如果已有照片且文件存在，则先删除旧照片
			if info.Photo != "" && t.PerformerPhotoExists(info.PerformerBasesID, info.Photo) {
				t.DeletePerformerPhoto(info.PerformerBasesID, info.Photo)
			}

			// 保存新照片
			photoID, err := t._savePerformerPhoto(info.PerformerBasesID, perforomerPhotoBase64)
			if err == nil { // 保存成功时才更新photo字段
				dataModels.Photo = photoID
				fieldsToUpdate = append(fieldsToUpdate, "photo")
			}
		}
	}
	lastScraperUpdateTime := datatype.CustomDate{}
	lastScraperUpdateTime.SetValue(core.TimeNow())
	dataModels.LastScraperUpdateTime = &lastScraperUpdateTime
	fieldsToUpdate = append(fieldsToUpdate, "lastScraperUpdateTime")
	return dataModels.Update(t.database(), &dataModels, fieldsToUpdate)
}

func (t Performer) DeleteByPerformerBasesIds(db *gorm.DB, performerBasesIds []string) error {
	return models.Performer{}.DeleteByPerformerBasesIds(db, performerBasesIds)
}

func (t Performer) DeleteByID(id string) error {
	db := t.database()
	return db.Transaction(func(tx *gorm.DB) error {
		info, err := t.InfoByID_DB(tx, id)
		if err != nil {
			return err
		}
		//删除演员
		if err := tx.Where("performer_id = ?", id).Delete(&models.PerformersTags{}).Error; err != nil {
			return err
		}
		err = models.Performer{}.DeleteById(tx, id)
		if err != nil {
			return err
		}
		//删除关联
		err = ResourcesPerformers{}.DeleteByPerformerID(tx, id)
		if err != nil {
			return err
		}
		err = ResourcesDirectors{}.DeleteByPerformerID(tx, id)
		if err != nil {
			return err
		}
		t.DeletePerformerPhoto(info.PerformerBasesID, info.Photo)
		return nil
	})
}

func (t Performer) GetDataListPerformerExpand(performerBasesId string) (*[]PerformerExpand, error) {
	db := t.database()
	list, err := models.Performer{}.DataListByPerformerBasesId(db, performerBasesId)
	if err != nil {
		return nil, err
	}
	dataList := make([]PerformerExpand, len(*list))
	for i := range *list {
		photoBase64 := ""
		if (*list)[i].Photo != "" {
			photoBase64, err = t.GetPerformerPhoto((*list)[i].PerformerBasesID, (*list)[i].Photo)
			if err != nil {
				photoBase64 = ""
			}
		}
		dataList[i] = PerformerExpand{PerformerInfo: (*list)[i], PhotoBase64: photoBase64}
	}
	return &dataList, nil
}

func (t Performer) MigratePerformer(performerId string, performerBasesId string) error {
	db := t.database()
	return db.Transaction(func(tx *gorm.DB) error {
		// 获取演员信息
		info, err := t.InfoByID_DB(tx, performerId)
		if err != nil {
			return err
		}
		// 更新演员的PerformerBasesID
		createdAt := datatype.CustomTime(core.TimeNow())
		performerModels := models.Performer{ID: performerId, PerformerBasesID: performerBasesId, CreatedAt: &createdAt}
		if err := tx.Where("performer_id = ?", performerId).Delete(&models.PerformersTags{}).Error; err != nil {
			return err
		}
		err = performerModels.Update(tx, &performerModels, []string{"performerBases_id", "addTime"})
		if err != nil {
			return err
		}
		// 迁移演员图片
		if info.Photo != "" {
			err = t.MovePerformerPhoto(info.PerformerBasesID, performerBasesId, info.Photo)
			if err != nil {
				return err
			}
		}
		return nil
	})
}
