package utils

import (
	"math/rand"
	"time"

	"github.com/go-faker/faker/v4"
	"github.com/vgofn/gormup/tests/models"
)

func FakeDocument() models.TestDocument {
	doc := models.TestDocument{
		Id: uint64(rand.Intn(999999)),
		DocType: models.TestDocType{
			Type: faker.Word(),
			Code: faker.Word(),
		},

		DetailId: 0,

		Title:      faker.Sentence(),
		Number:     int64(rand.Intn(999999)),
		Price:      float64(rand.Intn(999999) / 100),
		Transacted: false,

		Contact: models.TestContact{
			Name:    faker.Name(),
			Phone:   faker.Phonenumber(),
			Address: faker.Sentence(),
			Point:   []int{rand.Intn(999999), rand.Intn(999999)},
		},

		UpdatedAt: time.Now().Add(-2 * time.Hour),
		CreatedAt: time.Now().Add(-4 * time.Hour),
	}

	return doc
}

func FakeNewDetails() *models.TestDetails {
	return &models.TestDetails{
		Printable: true,
		Published: false,
		Comment:   faker.Sentence(),
	}
}

func FakeNewField() *models.TestField {
	return &models.TestField{
		Key:       faker.Name(),
		Value:     faker.Name(),
		UpdatedAt: time.Now().Add(-2 * time.Hour),
		CreatedAt: time.Now().Add(-4 * time.Hour),
	}
}
