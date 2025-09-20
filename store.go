package gormup

import (
	"context"

	"github.com/vgofn/gormup/internal/store"
)

func ContextWithStore(ctx context.Context) context.Context {
	return store.Inject(ctx)
}
