package localtest

import (
	"context"
	"testing"

	"simpleforge/locallib/localctx"
)

func TestTxContextProvidesInlineTxRunner(t *testing.T) {
	ctx := TxContext(t)
	called := false

	if err := localctx.WithinTx(ctx, func(txCtx context.Context) error {
		called = true
		return nil
	}); err != nil {
		t.Fatalf("WithinTx() error = %v", err)
	}
	if !called {
		t.Fatalf("transaction callback was not called")
	}
}
