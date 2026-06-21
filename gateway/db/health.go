package db

import (
	"context"
	"simpleforge/locallib/ldb"
)

type HealthDb struct {
	db *ldb.DB
}

func NewHealthDb(db *ldb.DB) HealthDb {
	return HealthDb{db: db}
}

func (d *HealthDb) GetHealth(ctx context.Context) error {
	err := d.db.Ping(ctx)
	if err != nil {
		return err
	}

	return nil
}
