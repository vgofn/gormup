package mock

import (
	"context"
	"database/sql/driver"
	"errors"
	"reflect"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/gorm"
)

func RowFromModel(db *gorm.DB, model any) (*sqlmock.Rows, error) {

	st := db.Session(&gorm.Session{
		NewDB: true,
	}).Model(model).Statement

	err := st.Parse(model)
	if err != nil {
		return nil, errors.New("parse error: " + err.Error())
	}

	rModel := reflect.ValueOf(st.Model)

	var columns []string
	var values []driver.Value

	for _, field := range st.Schema.Fields {
		if field.DBName == "" {
			continue
		}
		val, isZero := field.ValueOf(context.TODO(), rModel)
		if isZero {
			continue
		}
		valAware, ok := val.(driver.Valuer)
		if ok {
			val, err = valAware.Value()
			if err != nil {
				return nil, err
			}
		}
		columns = append(columns, field.DBName)
		values = append(values, val)
	}

	return sqlmock.NewRows(columns).AddRow(values...), nil
}
