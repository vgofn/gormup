package store

import (
	"context"
	"sync"
)

type Store interface {
	Store(key, val any)
	Load(key any) (any, bool)
	Delete(key any)
}

type ctxMarkerStore struct{}

func Inject(ctx context.Context) context.Context {
	return context.WithValue(ctx, ctxMarkerStore{}, Store(&sync.Map{}))
}

func Extract(ctx context.Context) Store {
	st, ok := ctx.Value(ctxMarkerStore{}).(Store)
	if ok && st != nil {
		return st
	}
	return nil
}
