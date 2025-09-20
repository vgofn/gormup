package models

import "time"

type TestField struct {
	Id         uint64 `gorm:"primaryKey"`
	DocumentId uint64
	Key        string
	Value      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (*TestField) TableName() string {
	return "test.fields"
}
