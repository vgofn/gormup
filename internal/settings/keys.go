package settings

import (
	"github.com/vgofn/gormup/internal/entity"
	"gorm.io/gorm"
)

const (
	PluginName = "gormup"
)

const (
	keyForce                  = "force"
	keyIsSupported            = PluginName + ":is_supported"
	keyCurrentEntity          = PluginName + ":current_entity"
	keyFetchCachingEnabled    = PluginName + ":fetch_caching_enabled"
	keySaveChangesOnlyEnabled = PluginName + ":save_changes_only_enabled"
)

func IsForce(db *gorm.DB) bool {
	return Get(db, keyForce, false)
}

func SetForce(db *gorm.DB) {
	Set(db, keyForce, true)
}

func IsSupported(db *gorm.DB) bool {
	return Get(db, keyIsSupported, false)
}

func SetSupported(db *gorm.DB) {
	Set(db, keyIsSupported, true)
}

func UnsetSupported(db *gorm.DB) {
	Delete(db, keyIsSupported)
}

func FetchCachingEnabled(db *gorm.DB, def bool) bool {
	return Get(db, keyFetchCachingEnabled, def)
}

func SetFetchCachingEnabled(db *gorm.DB, val bool) {
	Set(db, keyFetchCachingEnabled, val)
}

func SaveChangesOnlyEnabled(db *gorm.DB, def bool) bool {
	return Get(db, keySaveChangesOnlyEnabled, def)
}

func SetSaveChangesOnlyEnabled(db *gorm.DB, val bool) {
	Set(db, keySaveChangesOnlyEnabled, val)
}

func GetCurrentEntity(db *gorm.DB) *entity.Entity {
	return Get[*entity.Entity](db, keyCurrentEntity, nil)
}

func SetCurrentEntity(db *gorm.DB, entity *entity.Entity) {
	Set(db, keyCurrentEntity, entity)
}

func UnsetCurrentEntity(db *gorm.DB) {
	Delete(db, keyCurrentEntity)
}
