package localdb

import (
	"context"
)

func (db *DB) RunTx(ctx context.Context, fn func(context.Context) error) error {
	txCtx, tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}

	if err := fn(txCtx); err != nil {
		_ = tx.Rollback(txCtx)
		return err
	}

	return tx.Commit(txCtx)
}
