package entity

import (
	"context"
	"fmt"
	"reflect"

	"github.com/vgofn/gormup/internal/fn"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type Entity struct {
	RefValue reflect.Value
	Schema   *schema.Schema

	PrimaryKey            string
	AdditionalPrimaryKeys []string

	Primary string
	Fields  map[string]string
}

func FromStatement(st *gorm.Statement) *Entity {
	if st == nil {
		return nil
	}
	return Make(st.Context, st.ReflectValue, st.Schema, nil)
}

func Make(
	ctx context.Context,
	refValue reflect.Value,
	schema *schema.Schema,
	additionalPrimaryKeys []string,
) *Entity {
	if refValue.Kind() == reflect.Interface {
		refValue = refValue.Elem()
	}
	if !fn.IsValidEntityStruct(refValue) {
		return nil
	}
	if len(schema.PrimaryFields) != 1 {
		return nil
	}

	ent := &Entity{
		RefValue:   refValue,
		Schema:     schema,
		PrimaryKey: schema.PrioritizedPrimaryField.DBName,

		AdditionalPrimaryKeys: additionalPrimaryKeys,
	}

	primaryValue, isZero := schema.PrioritizedPrimaryField.ValueOf(ctx, refValue)
	if !isZero {
		ent.Primary = fn.ToString(primaryValue)
	} else {
		// с пустыми идентификаторами не создаем
		return nil
	}

	return ent
}

func (e *Entity) GetKey() string {
	if e == nil {
		return ""
	}
	return GetEntityKey(e.Schema.Table, e.PrimaryKey, e.Primary)
}

func (e *Entity) GetAdditionalKeys() (keys []string) {
	for _, pk := range e.AdditionalPrimaryKeys {
		if pk == e.PrimaryKey {
			continue
		}
		v, ok := e.Fields[pk]
		if ok {
			keys = append(keys, GetEntityKey(e.Schema.Table, pk, v))
		}
	}
	return
}

func (e *Entity) Value() any {
	return e.RefValue.Interface()
}

func (e *Entity) GetFields() map[string]string {
	if e == nil || e.Fields == nil {
		return map[string]string{}
	}
	return e.Fields
}

func (e *Entity) Sync(ctx context.Context) *Entity {
	if e == nil {
		return nil
	}

	e.Fields = make(map[string]string)
	for _, f := range e.Schema.Fields {
		if f.DBName == "" ||
			!f.Updatable ||
			f.AutoUpdateTime > 0 {
			continue
		}
		value, _ := f.ValueOf(ctx, e.RefValue)
		e.Fields[f.DBName] = fn.ToString(value)
	}

	return e
}

func GetEntityKey(table, column, value string) string {
	return fmt.Sprintf("%s.%s=%s", table, column, value)
}
