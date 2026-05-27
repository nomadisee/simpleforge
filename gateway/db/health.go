package db

import (
	"context"
	"simpleforge/libz/dbz"
)

type HealthDb struct {
	db *dbz.DB
}

func NewHealthDb(db *dbz.DB) HealthDb {
	return HealthDb{db: db}
}

func (d *HealthDb) GetHealth(ctx context.Context) error {
	err := d.db.Ping(ctx)
	if err != nil {
		return err
	}

	return nil
}
