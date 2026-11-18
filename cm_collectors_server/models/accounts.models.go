package models

import (
	"gorm.io/gorm"
	"time"
)

// AccountSettings is deliberately independent of config.yaml and shared media settings.
type AccountSettings struct {
	ID               uint     `gorm:"primaryKey" json:"-"`
	Enabled          bool     `json:"enabled"`
	GuestEnabled     bool     `json:"guestEnabled"`
	GuestLibraries   []string `gorm:"serializer:json;type:text" json:"guestLibraries"`
	InitialAdminID   string   `gorm:"size:20" json:"initialAdminId"`
	Revision         uint64   `json:"-"`
	DefaultTVEnabled *bool    `json:"defaultTVEnabled"`
	TVManaged        bool     `json:"tvManaged"`
}

func (s AccountSettings) DefaultTVAllowed() bool {
	if s.DefaultTVEnabled != nil {
		return *s.DefaultTVEnabled
	}
	return !s.TVManaged
}

func (AccountSettings) TableName() string { return "account_settings" }

type Account struct {
	Theme              string `gorm:"size:16" json:"-"`
	ID                 string `gorm:"primaryKey;size:20" json:"id"`
	Username           string `gorm:"uniqueIndex;size:80" json:"username"`
	PasswordHash       string `gorm:"size:100" json:"-"`
	Admin              bool   `json:"admin"`
	RoleID             string `gorm:"size:20;index" json:"roleId"`
	Disabled           bool   `json:"disabled"`
	MustChangePassword bool   `json:"mustChangePassword"`
}

func (Account) TableName() string { return "accounts" }

type AccountRole struct {
	ID        string   `gorm:"primaryKey;size:20" json:"id"`
	Name      string   `gorm:"uniqueIndex;size:80" json:"name"`
	Libraries []string `gorm:"serializer:json;type:text" json:"libraries"`
}

func (AccountRole) TableName() string { return "account_roles" }

type AccountSession struct {
	TokenHash string `gorm:"primaryKey;size:64"`
	UserID    string `gorm:"size:20;index"`
	Guest     bool
	Revision  uint64
	ExpiresAt time.Time `gorm:"index"`
}

func (AccountSession) TableName() string { return "account_sessions" }

type AccountMediaTicket struct {
	TokenHash     string    `gorm:"primaryKey;size:64"`
	SessionHash   string    `gorm:"size:64;index"`
	DramaSeriesID string    `gorm:"size:20"`
	ExpiresAt     time.Time `gorm:"index"`
}

func (AccountMediaTicket) TableName() string { return "account_media_tickets" }

// Subscription tokens are returned only by administrator management endpoints.
type TVSubscription struct {
	ID        string   `gorm:"primaryKey;size:20" json:"id"`
	Name      string   `gorm:"size:80" json:"name"`
	Libraries []string `gorm:"serializer:json;type:text" json:"libraries"`
	Disabled  bool     `json:"disabled"`
	TokenHash string   `gorm:"uniqueIndex;size:64" json:"-"`
	Token     string   `gorm:"size:64" json:"token,omitempty"`
}

func (TVSubscription) TableName() string { return "tv_subscriptions" }

type AccountPlayback struct {
	UserID       string    `gorm:"primaryKey;size:20" json:"-"`
	ResourceID   string    `gorm:"primaryKey;size:20" json:"resourceId"`
	LastPlayFile string    `gorm:"type:text" json:"lastPlayFile"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func (AccountPlayback) TableName() string { return "account_playback" }

type AccountProgress struct {
	UserID        string `gorm:"primaryKey;size:20" json:"-"`
	DramaSeriesID string `gorm:"primaryKey;size:20" json:"dramaSeriesId"`
	Data          string `gorm:"type:text" json:"data"`
}

func (AccountProgress) TableName() string { return "account_progress" }
func MigrateAccounts(db *gorm.DB) error {
	if err := db.AutoMigrate(&AccountSettings{}, &Account{}, &AccountRole{}, &AccountSession{}, &AccountMediaTicket{}, &TVSubscription{}, &AccountPlayback{}, &AccountProgress{}, &SearchFavorite{}); err != nil {
		return err
	}
	if err := db.Where(AccountSettings{ID: 1}).FirstOrCreate(&AccountSettings{ID: 1}).Error; err != nil {
		return err
	}
	var settings AccountSettings
	if err := db.First(&settings, 1).Error; err != nil {
		return err
	}
	if settings.DefaultTVEnabled == nil {
		return db.Model(&settings).Update("DefaultTVEnabled", !settings.TVManaged).Error
	}
	return nil
}
