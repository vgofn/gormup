package settings

import "gorm.io/gorm"

func Set(db *gorm.DB, key string, val any) {
	db.Statement.Settings.Store(key, val)
}

func Delete(db *gorm.DB, key string) {
	db.Statement.Settings.Delete(key)
}

func Get[T any](db *gorm.DB, key string, def T) T {
	v, ok := db.Statement.Settings.Load(key)
	if !ok {
		return def
	}
	out, ok := v.(T)
	if !ok {
		return def
	}
	return out
}
