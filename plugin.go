package gormup

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/vgofn/gormup/internal/entity"
	"github.com/vgofn/gormup/internal/fn"
	"github.com/vgofn/gormup/internal/registrar"
	"github.com/vgofn/gormup/internal/settings"
	"github.com/vgofn/gormup/internal/store"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

var ErrNotChanged = errors.New("not changed")
var ErrAlreadyFetched = errors.New("already fetched")

type Config struct {
	SaveChangesOnlyEnabled bool
	FetchCachingEnabled    bool
	AdditionalPrimaryKeys  map[string][]string
}

type plugin struct {
	config Config
}

func New(cfg Config) gorm.Plugin {
	return &plugin{
		config: cfg,
	}
}

func (p *plugin) Name() string {
	return settings.PluginName
}

// Initialize plugin, see life-cycle in callbacks.RegisterDefaultCallbacks
func (p *plugin) Initialize(db *gorm.DB) (err error) {

	queryCallback := db.Callback().Query()
	updateCallback := db.Callback().Update()
	createCallback := db.Callback().Create()
	deleteCallback := db.Callback().Update()

	r := registrar.New(p.Name())

	// queryCallbacks
	r.Add(queryCallback.Before("*"), "fetchFromCacheBeforeQuery", p.fetchFromCacheBeforeQuery)
	r.Add(queryCallback.After("gorm:query"), "setToStoreAfterQuery", p.setToStoreAfterQuery)
	r.Add(queryCallback.After("*"), "resetAfterQuery", p.resetAfterQuery)

	// updateCallbacks
	r.Add(updateCallback.Before("*"), "calcChangesBeforeUpdate", p.calcChangesBeforeUpdate)
	r.Add(updateCallback.After("*"), "resetAfterUpdate", p.resetAfterUpdate)

	// createCallback
	r.Add(createCallback.After("*"), "setToCacheAfterCreate", p.setToCacheAfterCreate)

	// deleteCallbacks
	r.Add(deleteCallback.After("*"), "deleteFromStoreBeforeDelete", p.deleteFromStoreBeforeDelete)

	return r.Register()
}

func (p *plugin) isFetchCachingDisabled(db *gorm.DB) bool {
	if settings.IsForce(db) {
		return true
	}
	return !settings.FetchCachingEnabled(db, p.config.FetchCachingEnabled)
}

func (p *plugin) isChangesForSavingDisabled(db *gorm.DB) bool {
	if settings.IsForce(db) {
		return true
	}
	return !settings.SaveChangesOnlyEnabled(db, p.config.SaveChangesOnlyEnabled)
}

func (p *plugin) getAdditionalPrimaryKeys(sch *schema.Schema) (keys []string) {
	if p.config.AdditionalPrimaryKeys != nil {
		for _, name := range p.config.AdditionalPrimaryKeys[sch.Table] {
			field := sch.LookUpField(name)
			if field != nil {
				keys = append(keys, field.DBName)
			}
		}
	}
	return keys
}

func (p *plugin) isFetchSupported(db *gorm.DB) bool {
	if db.Error != nil {
		return false
	}
	if db.Statement == nil ||
		db.Statement.Schema == nil ||
		len(db.Statement.Schema.PrimaryFields) > 1 {
		return false
	}

	if db.Statement.SkipHooks {
		return false
	}

	isSelectAll := len(db.Statement.Selects) == 0 ||
		slices.Contains(db.Statement.Selects, "*")
	if !isSelectAll {
		return false
	}

	dest := reflect.ValueOf(db.Statement.Dest)
	if fn.GetModelType(dest).String() != db.Statement.Schema.ModelType.String() {
		return false
	}

	return true
}

func (p *plugin) fetchFromCacheBeforeQuery(db *gorm.DB) {
	if !p.isFetchSupported(db) {
		return
	}

	settings.SetSupported(db)

	if p.isFetchCachingDisabled(db) {
		return
	}

	p.getEntities(db)
}

func (p *plugin) getEntities(db *gorm.DB) {
	// try to get Entity by primary key
	extracted := p.getEntitiesByColumn(db, db.Statement.Schema.PrioritizedPrimaryField.DBName)
	if extracted {
		return
	}

	for _, primaryKey := range p.getAdditionalPrimaryKeys(db.Statement.Schema) {
		// try to get Entity by additional primary key
		extracted = p.getEntitiesByColumn(db, primaryKey)
		if extracted {
			return
		}
	}
}

func (p *plugin) getEntitiesByColumn(db *gorm.DB, columnName string) bool {
	values, ok := p.extractColumnValuesFromConditions(db.Statement, columnName)
	if !ok || len(values) == 0 {
		return false
	}

	ctx := db.Statement.Context
	tableName := db.Statement.Schema.Table

	reflectModels := make([]reflect.Value, len(values))
	for i, value := range values {
		ent := store.GetByField(ctx, tableName, columnName, value)
		if ent != nil {
			reflectModels[i] = ent.RefValue
		} else {
			return false
		}
	}

	if len(reflectModels) != len(values) {
		return false
	}

	// set destination value
	fn.SetValue(reflect.ValueOf(db.Statement.Dest), reflectModels...)

	// set error for skip query
	db.Error = ErrAlreadyFetched

	return true
}

func (p *plugin) setToStoreAfterQuery(db *gorm.DB) {
	if db.Error != nil {
		return
	}

	if !settings.IsSupported(db) {
		return
	}

	p.setEntities(db)
}

func (p *plugin) resetAfterQuery(db *gorm.DB) {
	defer settings.UnsetSupported(db)

	if !settings.IsSupported(db) {
		return
	}

	if errors.Is(db.Error, ErrAlreadyFetched) {
		db.Error = nil
		return
	}
}

func (p *plugin) setToCacheAfterCreate(db *gorm.DB) {
	if db.Error != nil {
		return
	}
	p.setEntities(db)
}

func (p *plugin) deleteFromStoreBeforeDelete(db *gorm.DB) {
	if db.Error != nil {
		return
	}

	entityKeys := p.extractCurrentEntityKeys(db.Statement)
	if len(entityKeys) > 0 {
		for _, entityKey := range entityKeys {
			store.Delete(db.Statement.Context, entityKey)
		}
	}
}

func (p *plugin) setEntities(db *gorm.DB) {
	ctx := db.Statement.Context
	additionalKeys := p.getAdditionalPrimaryKeys(db.Statement.Schema)
	values := p.extractEntityValues(db.Statement.Dest)
	for _, value := range values {
		ent := entity.Make(
			ctx,
			value,
			db.Statement.Schema,
			additionalKeys,
		)
		if ent == nil {
			return
		}
		store.Add(ctx, ent)
	}
}

func (p *plugin) extractEntityValues(dest any) (out []reflect.Value) {

	val := reflect.ValueOf(dest)

	if fn.Is2PointerOfStruct(val.Type()) {
		val = val.Elem()
	}

	if fn.IsValidEntityStruct(val) {
		return []reflect.Value{val}
	}

	if fn.IsPointerOfArray(val.Type()) {
		val = val.Elem()
		length := val.Len()
		i := 0
		for {
			if i >= length {
				break
			}
			el := val.Index(i)
			if fn.IsValidEntityStruct(el) {
				out = append(out, el)
			}
			i += 1
		}
		return out
	}

	return nil
}

func (p *plugin) extractColumnValuesFromConditions(st *gorm.Statement, columnName string) ([]string, bool) {
	if len(st.Clauses) == 0 {
		return nil, false
	}

	field := st.Schema.LookUpField(columnName)
	if field == nil {
		return nil, false
	}

	dbColumnName := field.DBName
	tableName := st.Schema.Table

	var clauseWhere clause.Clause
	for _, cl := range st.Clauses {
		if cl.Name == "WHERE" {
			clauseWhere = cl
			break
		}
	}

	if clauseWhere.Name != "WHERE" {
		return nil, false
	}

	where, ok := clauseWhere.Expression.(clause.Where)
	if !ok {
		return nil, false
	}
	if len(where.Exprs) != 1 {
		return nil, false
	}

	switch expr := where.Exprs[0].(type) {
	case clause.Expr:
		if len(expr.Vars) != 1 {
			return nil, false
		}

		given := strings.ToLower(strings.ReplaceAll(expr.SQL, " ", ""))
		expect := strings.ToLower(fmt.Sprintf("%s=?", dbColumnName))
		if given != expect {
			return nil, false
		}
		return []string{fn.ToString(expr.Vars[0])}, true
	case clause.IN:
		if len(expr.Values) != 1 {
			return nil, false
		}
		col, ok := expr.Column.(clause.Column)
		if !ok {
			return nil, false
		}
		if col.Table != clause.CurrentTable && col.Table != tableName {
			return nil, false
		}
		if col.Name != clause.PrimaryKey && col.Name != dbColumnName {
			return nil, false
		}
		values := make([]string, len(expr.Values))
		for i, v := range expr.Values {
			values[i] = fn.ToString(v)
		}
		return values, true
	case clause.Eq:
		col, ok := expr.Column.(clause.Column)
		if !ok {
			return nil, false
		}
		if col.Table != clause.CurrentTable && col.Table != tableName {
			return nil, false
		}
		if col.Name != clause.PrimaryKey && col.Name != dbColumnName {
			return nil, false
		}
		return []string{fn.ToString(expr.Value)}, true
	}

	return nil, false
}

func (p *plugin) extractCurrentEntityKeys(st *gorm.Statement) []string {
	if st == nil || st.Schema == nil {
		return nil
	}

	primaryKey := st.Schema.PrioritizedPrimaryField.DBName
	tableName := st.Schema.Table

	primaryValues, ok := p.extractColumnValuesFromConditions(st, primaryKey)
	if !ok {
		return nil
	}

	keys := make([]string, 0, len(primaryValues))
	for _, primaryValue := range primaryValues {
		keys = append(keys, entity.GetEntityKey(tableName, primaryKey, primaryValue))
	}

	return keys
}

func (p *plugin) calcChangesBeforeUpdate(db *gorm.DB) {
	if db.Error != nil ||
		db.Statement.SkipHooks ||
		p.isChangesForSavingDisabled(db) {
		return
	}

	selectColumns, restricted := db.Statement.SelectAndOmitColumns(false, false)
	if restricted {
		// not supported, already restricted
		return
	}

	savingEntity := entity.FromStatement(db.Statement)
	if savingEntity == nil {
		// saving value not supported
		return
	}

	settings.SetCurrentEntity(db, savingEntity)

	prevEntity := store.Get(db.Statement.Context, savingEntity.GetKey())
	if prevEntity == nil {
		// prev Entity not found in cache
		return
	}

	p.calcChanges(db.Statement.Context, selectColumns, savingEntity, prevEntity)

	selects := make([]string, 0, len(selectColumns))
	omits := make([]string, 0, len(selectColumns))
	for field, isSelect := range selectColumns {
		if isSelect {
			selects = append(selects, field)
		} else {
			omits = append(omits, field)
		}
	}

	if len(selects) == 0 {
		// nothing to update
		db.Error = ErrNotChanged
		return
	}

	db.Statement.Selects = selects
	db.Statement.Omits = omits
}

func (p *plugin) calcChanges(ctx context.Context, selectColumns map[string]bool, savingEntity, prevEntity *entity.Entity) {
	sch := savingEntity.Schema

	savingFields := savingEntity.Sync(ctx).GetFields()
	prevFields := prevEntity.GetFields()

	// calc changes for base fields
	for fieldName, savingValue := range savingFields {
		selectColumns[fieldName] = savingValue != prevFields[fieldName]
	}

	// calc changes for references of relationships
	for _, rel := range sch.Relationships.Relations {
		selectColumns[rel.Field.Name] = false

		_, isZero := rel.Field.ValueOf(ctx, savingEntity.RefValue)
		if !isZero {

			rv := rel.Field.ReflectValueOf(ctx, savingEntity.RefValue) // relation reflect value
			rv = reflect.Indirect(rv)

			var rvItems []reflect.Value

			switch rv.Kind() {
			case reflect.Slice, reflect.Array:
				println("-->", rel.Name, rv.Len())
				for i := 0; i < rv.Len(); i++ {
					rvItems = append(rvItems, reflect.Indirect(rv.Index(i)).Addr())
				}
			case reflect.Struct:
				rvItems = append(rvItems, rv.Addr())
			}

			for _, ref := range rel.References {
				if !ref.OwnPrimaryKey {
					for _, rvItem := range rvItems {
						pv, pvIsZero := ref.PrimaryKey.ValueOf(ctx, rvItem)
						if pvIsZero {
							// if primary key of relation is zero, then it is new relation
							selectColumns[ref.ForeignKey.DBName] = true
							selectColumns[rel.Field.Name] = true
							println(rel.Name, ref.ForeignKey.Name, pvIsZero, pv)
						} else {
							fv, fvIsZero := ref.ForeignKey.ValueOf(ctx, savingEntity.RefValue)
							// if Entity has not a reference or reference is changed
							if fvIsZero || fn.ToString(fv) != fn.ToString(pv) {
								println(rel.Name, ref.ForeignKey.Name, fvIsZero, fn.ToString(fv), fn.ToString(pv))
								selectColumns[ref.ForeignKey.DBName] = true
								selectColumns[rel.Field.Name] = true
							}
						}
					}
				} else {
					selectColumns[rel.Field.Name] = true
				}
			}

		}
	}

	// skip not updatable fields
	for fieldName, isSelect := range selectColumns {
		if !isSelect {
			continue
		}
		field := sch.LookUpField(fieldName)
		if field == nil || !field.Updatable || field.AutoUpdateTime > 0 {
			// skip unknown or not updatable or auto update time
			delete(selectColumns, fieldName)
		}
	}
}

func (p *plugin) resetAfterUpdate(db *gorm.DB) {
	defer settings.UnsetCurrentEntity(db)

	entityKeys := p.extractCurrentEntityKeys(db.Statement)
	if len(entityKeys) > 0 {
		for _, key := range entityKeys {
			store.Delete(db.Statement.Context, key)
		}
	}

	if errors.Is(db.Error, ErrNotChanged) {
		db.Error = nil
		db.RowsAffected = -1
	}

	if db.Error == nil {
		currentEntity := settings.GetCurrentEntity(db)
		if currentEntity != nil {
			store.Add(db.Statement.Context, currentEntity)
		}
	}
}
