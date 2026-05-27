package localctx

import (
	"context"
	"errors"
)

var ErrMissingTxRunner = errors.New("missing transaction runner in context")

type TxRunner func(ctx context.Context, fn func(context.Context) error) error

type TxRunnerCtxKey struct{}

func WithTxRunner(ctx context.Context, runner TxRunner) context.Context {
	return context.WithValue(ctx, TxRunnerCtxKey{}, runner)
}

func WithinTx(ctx context.Context, fn func(context.Context) error) error {
	runner, ok := ctx.Value(TxRunnerCtxKey{}).(TxRunner)
	if !ok {
		return ErrMissingTxRunner
	}

	return runner(ctx, fn)
}
