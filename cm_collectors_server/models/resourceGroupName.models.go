package models

import (
	"cm_collectors_server/core"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 未命名的组没有记录。每次写入使用新的版本，避免清空再命名后旧窗口覆盖新名称。
type ResourceGroupName struct {
	FilesBasesID string    `gorm:"column:filesBases_id;type:char(20);primaryKey" json:"-"`
	GroupID      string    `gorm:"type:char(20);primaryKey" json:"-"`
	Name         string    `gorm:"size:50;not null" json:"name"`
	Version      string    `gorm:"type:char(20);not null" json:"version"`
	UpdatedAt    time.Time `json:"-"`
}

func (ResourceGroupName) TableName() string { return "resource_group_names" }

func (ResourceGroups) Names(db *gorm.DB, library string, ids []string) (map[string]ResourceGroupName, error) {
	result := make(map[string]ResourceGroupName, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []ResourceGroupName
	if err := db.Where("filesBases_id = ? AND group_id IN ?", library, ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.GroupID] = row
	}
	return result, nil
}

func (ResourceGroups) Rename(db *gorm.DB, library, group, name, version string) (ResourceGroupName, error) {
	var next ResourceGroupName
	if scope := ScopeOf(db); scope != nil && scope.Restricted {
		return next, errors.New("仅管理员可编辑组名")
	}
	if strings.IndexFunc(name, unicode.IsControl) >= 0 || strings.ContainsAny(name, "\u2028\u2029") {
		return next, errors.New("组名不能包含换行或控制字符")
	}
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > 50 {
		return next, errors.New("组名不能超过 50 个字符")
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		if _, err := groupMembers(tx, library, group); err != nil {
			return err
		}
		var current ResourceGroupName
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("filesBases_id = ? AND group_id = ?", library, group).Limit(1).Find(&current).Error; err != nil {
			return err
		}
		if current.Version != version {
			return errors.New("组名已被其他管理员修改，请重新打开分组后再试")
		}
		if current.Name == name {
			next = current
			return nil
		}
		if name == "" {
			return tx.Delete(&current).Error
		}
		next = ResourceGroupName{FilesBasesID: library, GroupID: group, Name: name, Version: core.GenerateUniqueID()}
		if version == "" {
			return tx.Create(&next).Error
		}
		return tx.Model(&current).Updates(&next).Error
	})
	return next, err
}
