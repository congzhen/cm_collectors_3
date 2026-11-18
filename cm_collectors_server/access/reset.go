package access

import (
	"cm_collectors_server/models"
	"errors"
	"gorm.io/gorm"
)

// ResetInitialAdministrator is only exposed through the local CLI, never HTTP.
func ResetInitialAdministrator(db *gorm.DB, password string) error {
	hash, err := Password(password)
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		s, err := Settings(tx)
		if err != nil {
			return err
		}
		if s.InitialAdminID == "" {
			return errors.New("尚未初始化用户系统")
		}
		result := tx.Model(&models.Account{}).Where("id = ?", s.InitialAdminID).Updates(map[string]any{"password_hash": hash, "disabled": false, "admin": true, "must_change_password": true})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("初始管理员不存在")
		}
		return tx.Delete(&models.AccountSession{}, "user_id = ?", s.InitialAdminID).Error
	})
}
