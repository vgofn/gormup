package gormup

import (
	"github.com/vgofn/gormup/internal/settings"
	"gorm.io/gorm"
)

// Force - disable cache for fetch and disable save changes only
func Force(db *gorm.DB) *gorm.DB {
	settings.SetForce(db)
	return db
}

// WithCaching - enable cache for fetch, if it's disabled via plugin config
func WithCaching(db *gorm.DB) *gorm.DB {
	settings.SetFetchCachingEnabled(db, true)
	return db
}

func WithoutCaching(db *gorm.DB) *gorm.DB {
	settings.SetFetchCachingEnabled(db, false)
	return db
}

func WithSaveChangesOnly(db *gorm.DB) *gorm.DB {
	settings.SetSaveChangesOnlyEnabled(db, true)
	return db
}

func WithoutSaveChangesOnly(db *gorm.DB) *gorm.DB {
	settings.SetSaveChangesOnlyEnabled(db, false)
	return db
}
