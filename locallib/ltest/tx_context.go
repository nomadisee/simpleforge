package ltest

import (
	"context"
	"simpleforge/locallib/lctx"
	"testing"
)

func TxContext(t *testing.T) context.Context {
	t.Helper()
	return lctx.WithTxRunner(context.Background(), func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
}
