package models

import (
	"time"

	"gorm.io/gorm"
)

type TestDocType struct {
	Type string
	Code string
}

type TestDocument struct {
	Id      uint64      `gorm:"primaryKey"`
	DocType TestDocType `gorm:"embedded;embeddedPrefix:doc_"`

	DetailId uint64 `gorm:"column:detail_id"`

	Title  string  `gorm:"column:title"`
	Number int64   `gorm:"column:number"`
	Price  float64 `gorm:"column:price"`

	Transacted   bool       `gorm:"column:transacted"`
	TransactedAt *time.Time `gorm:"column:transacted_at"`

	Contact TestContact `gorm:"column:contact;type:json"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	Details *TestDetails `gorm:"foreignkey:DetailId;references:Id" json:"-"`
	Fields  []*TestField `gorm:"foreignkey:DocumentId;references:Id" json:"-"`
}

func (*TestDocument) TableName() string {
	return "test.documents"
}
