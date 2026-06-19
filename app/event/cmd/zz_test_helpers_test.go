package cmd

import (
	"context"
	"simpleforge/locallib/localctx"
	"testing"
)

func testTxContext(t *testing.T) context.Context {
	t.Helper()
	return localctx.WithTxRunner(context.Background(), func(ctx context.Context, fn func(context.Context) error) error {
		return fn(ctx)
	})
}
