package models

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

func RecordAccountPlayback(db *gorm.DB, userID, resourceID, file string, now time.Time) error {
	return db.Transaction(func(tx *gorm.DB) error {
		p := AccountPlayback{UserID: userID, ResourceID: resourceID, LastPlayFile: file, UpdatedAt: now}
		if err := tx.Save(&p).Error; err != nil {
			return err
		}
		if err := tx.Model(&Resources{}).Where("id = ?", resourceID).Update("hot", gorm.Expr("COALESCE(hot, 0) + 1")).Error; err != nil {
			return err
		}
		return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "resources_id"}, {Name: "play_date"}}, DoUpdates: clause.Assignments(map[string]any{"play_count": gorm.Expr("play_count + 1")})}).Create(&ResourcePlayDaily{ResourcesID: resourceID, PlayDate: now.Format("2006-01-02"), PlayCount: 1}).Error
	})
}
