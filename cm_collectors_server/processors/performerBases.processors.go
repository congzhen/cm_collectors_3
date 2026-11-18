package processors

import (
	"cm_collectors_server/core"
	"cm_collectors_server/datatype"
	"cm_collectors_server/models"
	"encoding/json"
	"fmt"

	"gorm.io/gorm"
)

type PerformerBases struct {
	DB *gorm.DB `json:"-"`
}

func (accountProcessor PerformerBases) DataList() (*[]models.PerformerBases, error) {
	return models.PerformerBases{}.DataList(accountProcessor.database())
}

func (accountProcessor PerformerBases) InfoById(id string) (*models.PerformerBases, error) {
	return models.PerformerBases{}.InfoById(accountProcessor.database(), id)
}

func (accountProcessor PerformerBases) Update(par *datatype.ReqParam_UpdatePerformerBases) error {
	performerBasesModels := models.PerformerBases{
		ID:     par.ID,
		Name:   par.Name,
		Sort:   par.Sort,
		Status: par.Status,
	}
	return performerBasesModels.Update(accountProcessor.database(), &performerBasesModels, []string{"name", "sort", "status"})
}

func (accountProcessor PerformerBases) GetTotal() (int64, error) {
	return models.PerformerBases{}.GetTotal(accountProcessor.database())
}

func (t PerformerBases) Create(name string) (string, error) {
	id := core.GenerateUniqueID()
	db := t.database()
	createdAt := datatype.CustomTime(core.TimeNow())
	tagTotal, err := t.GetTotal()
	if err != nil {
		return id, err
	}
	performerBasesModels := models.PerformerBases{
		ID:        id,
		Name:      name,
		Sort:      int(tagTotal) + 1,
		CreatedAt: &createdAt,
		Status:    true,
	}
	return id, performerBasesModels.Create(db, &performerBasesModels)
}

// DeleteByID 真实删除演员库。
// 演员库删除需要同时保护两类数据：
// 1. 演员记录本身，存在演员时不能删除所属库。
// 2. 文件库到演员库的关联关系，仍被文件库引用时不能删除，避免文件库配置指向不存在的演员库。
func (accountProcessor PerformerBases) DeleteByID(id string) error {
	db := accountProcessor.database()
	return db.Transaction(func(tx *gorm.DB) error {
		// 演员库内还有演员时拒绝删除，这是“库内是否还有记录”的核心判断。
		performerTotal, err := models.Performer{}.CountByPerformerBasesID(tx, id)
		if err != nil {
			return err
		}
		if performerTotal > 0 {
			return fmt.Errorf("演员库中还有 %d 条演员记录，无法删除", performerTotal)
		}

		// 即使演员数量为 0，只要文件库配置仍引用该演员库，也不能直接删除。
		// 否则文件库的主演员库、关联演员库选择会出现悬空引用。
		relatedTotal, err := models.FilesRelatedPerformerBases{}.CountByPerformerBasesID(tx, id)
		if err != nil {
			return err
		}
		if relatedTotal > 0 {
			return fmt.Errorf("演员库仍被 %d 个文件库关联，无法删除", relatedTotal)
		}

		// 所有保护条件通过后才删除主表记录；事务为后续扩展关联清理保留一致性边界。
		var classIDs []string
		if err := tx.Model(&models.PerformerTagClass{}).Where("performerBases_id = ?", id).Pluck("id", &classIDs).Error; err != nil {
			return err
		}
		if len(classIDs) > 0 {
			var tagIDs []string
			if err := tx.Model(&models.PerformerTag{}).Where("performerTagClass_id IN ?", classIDs).Pluck("id", &tagIDs).Error; err != nil {
				return err
			}
			if len(tagIDs) > 0 {
				if err := tx.Where("performer_tag_id IN ?", tagIDs).Delete(&models.PerformersTags{}).Error; err != nil {
					return err
				}
				if err := tx.Where("id IN ?", tagIDs).Delete(&models.PerformerTag{}).Error; err != nil {
					return err
				}
			}
			if err := tx.Where("id IN ?", classIDs).Delete(&models.PerformerTagClass{}).Error; err != nil {
				return err
			}
		}
		return models.PerformerBases{}.DeleteByID(tx, id)
	})
}

func (accountProcessor PerformerBases) Export(id string) (string, error) {
	dataList, err := Performer{DB: accountProcessor.database()}.GetDataListPerformerExpand(id)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(dataList)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
func (accountProcessor PerformerBases) Import(performerDatabaseId, content string, reconstructId bool) (int, error) {
	var dataList []PerformerExpand
	err := json.Unmarshal([]byte(content), &dataList)
	if err != nil {
		return 0, err
	}
	db := accountProcessor.database()
	var importNum int
	err = db.Transaction(func(tx *gorm.DB) error {
		for _, data := range dataList {
			data.PerformerInfo.PerformerBasesID = performerDatabaseId
			performerInfo, _ := Performer{DB: accountProcessor.database()}.InfoByID_DB(tx, data.PerformerInfo.ID)
			if performerInfo.ID != "" {
				if reconstructId {
					data.PerformerInfo.ID = core.GenerateUniqueID()
				} else {
					continue
				}
			}
			err := Performer{DB: accountProcessor.database()}.CreateByModelsPerformer_DB(tx, &data.PerformerInfo, data.PhotoBase64)
			if err != nil {
				return err
			}
			importNum++
		}
		return nil
	})
	return importNum, err
}
