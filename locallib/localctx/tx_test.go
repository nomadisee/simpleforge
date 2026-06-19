package localctx

import (
	"context"
	"errors"
	"testing"
)

func TestWithinTxRequiresRunnerInContext(t *testing.T) {
	err := WithinTx(context.Background(), func(context.Context) error { return nil })
	if !errors.Is(err, ErrMissingTxRunner) {
		t.Fatalf("WithinTx() error = %v, want %v", err, ErrMissingTxRunner)
	}
}

func TestWithinTxUsesRunnerFromContext(t *testing.T) {
	calledRunner := false
	calledFn := false
	marker := struct{}{}
	base := context.WithValue(context.Background(), marker, "kept")

	ctx := WithTxRunner(base, func(ctx context.Context, fn func(context.Context) error) error {
		calledRunner = true
		if ctx.Value(marker) != "kept" {
			t.Fatalf("runner context lost parent values")
		}
		return fn(context.WithValue(ctx, marker, "tx"))
	})

	err := WithinTx(ctx, func(ctx context.Context) error {
		calledFn = true
		if ctx.Value(marker) != "tx" {
			t.Fatalf("fn context = %v, want tx context", ctx.Value(marker))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WithinTx() error = %v", err)
	}
	if !calledRunner || !calledFn {
		t.Fatalf("calledRunner=%v calledFn=%v, want both true", calledRunner, calledFn)
	}
}

func TestWithinTxReturnsFunctionError(t *testing.T) {
	want := errors.New("boom")
	ctx := WithTxRunner(context.Background(), func(ctx context.Context, fn func(context.Context) error) error {
		return fn(ctx)
	})

	err := WithinTx(ctx, func(context.Context) error { return want })
	if !errors.Is(err, want) {
		t.Fatalf("WithinTx() error = %v, want %v", err, want)
	}
}
