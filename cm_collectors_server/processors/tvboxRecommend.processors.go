package processors

import (
	"cm_collectors_server/core"
	"cm_collectors_server/datatype"
	"cm_collectors_server/models"
	"fmt"

	"gorm.io/gorm"
)

type TvboxRecommend struct {
	DB *gorm.DB `json:"-"`
}

func (accountProcessor TvboxRecommend) List() (*[]models.TvboxRecommend, error) {
	return models.TvboxRecommend{}.List(accountProcessor.database())
}

func (accountProcessor TvboxRecommend) Add(resourceId string) error {
	db := accountProcessor.database()
	exists, err := models.TvboxRecommend{}.ExistsByResourceID(db, resourceId)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("该资源已在TVBox推荐列表中")
	}
	maxSort, err := models.TvboxRecommend{}.MaxSort(db)
	if err != nil {
		return err
	}
	record := &models.TvboxRecommend{
		ID:         core.GenerateUniqueID(),
		ResourceID: resourceId,
		Sort:       maxSort + 1,
	}
	return models.TvboxRecommend{}.Create(db, record)
}

func (accountProcessor TvboxRecommend) Delete(id string) error {
	return models.TvboxRecommend{}.DeleteByID(accountProcessor.database(), id)
}

func (accountProcessor TvboxRecommend) UpdateSort(items []datatype.ReqParam_TvboxRecommendSort) error {
	db := accountProcessor.database()
	return db.Transaction(func(tx *gorm.DB) error {
		m := models.TvboxRecommend{}
		for _, item := range items {
			if err := m.UpdateSort(tx, item.ID, item.Sort); err != nil {
				return err
			}
		}
		return nil
	})
}
