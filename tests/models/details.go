package models

import (
	"time"

	"gorm.io/gorm"
)

type TestDetails struct {
	Id uint64 `gorm:"primaryKey"`

	Printable bool
	Published bool
	Comment   string

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (*TestDetails) TableName() string {
	return "test.details"
}
