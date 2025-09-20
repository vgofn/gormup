package store

import (
	"context"

	"github.com/vgofn/gormup/internal/entity"
)

func Add(ctx context.Context, ent *entity.Entity) {
	if ent == nil {
		return
	}
	st := Extract(ctx)
	if st == nil {
		return
	}

	st.Store(ent.GetKey(), ent.Sync(ctx))
	for _, key := range ent.GetAdditionalKeys() {
		st.Store(key, ent)
	}
}

func Get(ctx context.Context, key string) (ent *entity.Entity) {
	st := Extract(ctx)
	if st == nil {
		return
	}

	v, ok := st.Load(key)
	if !ok {
		return nil
	}
	ent, _ = v.(*entity.Entity)
	return ent
}

func GetByField(ctx context.Context, table, filed, val string) *entity.Entity {
	return Get(ctx, entity.GetEntityKey(table, filed, val))
}

func Delete(ctx context.Context, key string) {
	st := Extract(ctx)
	if st == nil {
		return
	}

	ent := Get(ctx, key)
	if ent == nil {
		return
	}

	st.Delete(key)
	for _, k := range ent.GetAdditionalKeys() {
		st.Delete(k)
	}
}
