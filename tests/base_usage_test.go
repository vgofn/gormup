package tests

import (
	"context"
	"math/rand"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"github.com/vgofn/gormup"
	"github.com/vgofn/gormup/tests/mock"
	"github.com/vgofn/gormup/tests/models"
	"github.com/vgofn/gormup/tests/utils"
)

func TestBaseUsage(t *testing.T) {
	gormDB, dbMock, err := mock.NewMockGorm()
	require.NoError(t, err, "expected no error from NewMockGorm")

	// register plugin
	err = gormDB.Use(gormup.New(gormup.Config{
		SaveChangesOnlyEnabled: true,
		FetchCachingEnabled:    true,
	}))
	require.NoError(t, err, "expected no error from UseGormUp")

	ctx := context.Background()
	ctx = gormup.ContextWithStore(ctx)

	gormDB = gormDB.WithContext(ctx)

	expectedDoc := utils.FakeDocument()
	docId := expectedDoc.Id

	// find from db

	rows, err := mock.RowFromModel(gormDB, expectedDoc)
	require.NoError(t, err, "expected no error from RowFromModel")

	dbMock.ExpectQuery(`SELECT(.+)FROM(.+)documents(.+)WHERE(.+)`).
		WithArgs(expectedDoc.Id).
		WillReturnRows(rows)

	found := models.TestDocument{}
	res := gormDB.Find(&found, docId)
	require.NoError(t, res.Error)

	require.NoError(t, dbMock.ExpectationsWereMet())
	require.Equal(t, expectedDoc, found)

	// find from context cache

	cached := models.TestDocument{}
	res = gormDB.Find(&cached, docId)
	require.NoError(t, res.Error)

	require.NoError(t, dbMock.ExpectationsWereMet())
	require.Equal(t, found, cached)

	// find without using store

	rows, err = mock.RowFromModel(gormDB, expectedDoc)
	require.NoError(t, err, "expected no error from RowFromModel")

	dbMock.ExpectQuery(`SELECT(.+)FROM(.+)documents(.+)WHERE(.+)`).
		WithArgs(expectedDoc.Id).
		WillReturnRows(rows)

	newFound := models.TestDocument{}
	res = gormDB.Scopes(gormup.WithoutCaching).Find(&newFound, docId)
	require.NoError(t, res.Error)
	require.NoError(t, dbMock.ExpectationsWereMet())
	require.Equal(t, expectedDoc, newFound)

	// update only one

	found.Number = found.Number + int64(rand.Intn(99))
	prevUpdatedAt := found.UpdatedAt
	now := time.Now()

	dbMock.ExpectBegin()
	dbMock.ExpectExec(`UPDATE(.+)documents(.+)SET(.+)WHERE(.+)`).
		WithArgs(found.Number, mock.ArgTimeAfter(now), found.Id).
		WillReturnResult(sqlmock.NewResult(1, 1))
	dbMock.ExpectCommit()

	found.Details = nil

	res = gormDB.Save(&found)
	require.NoError(t, res.Error)
	require.NoError(t, dbMock.ExpectationsWereMet())
	require.True(t, res.RowsAffected == 1, "expected RowsAffected=1")
	require.Truef(t, found.UpdatedAt.After(prevUpdatedAt), "expected update updated_at: >%s, given: %s", prevUpdatedAt, found.UpdatedAt)

	// nothing update 1

	res = gormDB.Save(found)
	require.NoError(t, res.Error)
	require.NoError(t, dbMock.ExpectationsWereMet())
	require.True(t, res.RowsAffected == -1)

	// nothing update 2

	res = gormDB.Save(&found)
	require.NoError(t, res.Error)
	require.NoError(t, dbMock.ExpectationsWereMet())
	require.True(t, res.RowsAffected == -1)

	// update relationship 1

	newDetails := utils.FakeNewDetails()
	require.Equal(t, newDetails.Id, uint64(0), "new details must be without a primary key")
	found.Details = newDetails
	expectedDetailId := uint64(123)

	dbMock.ExpectBegin()
	dbMock.ExpectQuery(`INSERT INTO(.+)details(.+)RETURNING(.+)`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(expectedDetailId))
	dbMock.ExpectExec(`UPDATE(.+)documents(.+)SET(.+)WHERE(.+)`).
		WithArgs(expectedDetailId, mock.ArgTimeAfter(now), found.Id).
		WillReturnResult(sqlmock.NewResult(1, 1))
	dbMock.ExpectCommit()

	res = gormDB.Save(&found)
	require.NoError(t, res.Error)
	require.True(t, res.RowsAffected == 1)
	require.Equal(t, expectedDetailId, newDetails.Id)
	require.Equal(t, expectedDetailId, found.Details.Id)
	require.NoError(t, dbMock.ExpectationsWereMet())

	// nothing update 3

	res = gormDB.Save(found)
	require.NoError(t, res.Error)
	require.NoError(t, dbMock.ExpectationsWereMet())
	require.True(t, res.RowsAffected == -1)

	// update relationship 2

	println("---- update relationship 2")

	fieldIdO := uint64(1)
	fieldId1 := uint64(2)
	fields := []*models.TestField{
		utils.FakeNewField(),
		utils.FakeNewField(),
	}
	found.Fields = fields
	fields[0].Id = 123

	dbMock.ExpectBegin()
	dbMock.ExpectExec(`UPDATE(.+)documents(.+)SET(.+)WHERE(.+)`).
		WithArgs(mock.ArgTimeAfter(now), found.Id).
		WillReturnResult(sqlmock.NewResult(1, 1))
	dbMock.ExpectQuery(`INSERT INTO(.+)fields(.+)RETURNING(.+)`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(fieldIdO).AddRow(fieldId1))
	dbMock.ExpectCommit()

	res = gormDB.Save(&found)
	require.NoError(t, res.Error)
	require.True(t, res.RowsAffected == 1)
	require.True(t, fields[0].Id == fieldIdO)
	require.True(t, fields[1].Id == fieldId1)
	require.NoError(t, dbMock.ExpectationsWereMet())

	dbMock.ExpectClose()
	sqlDB, err := gormDB.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
}
