package db

import (
	"context"
	"simpleforge/locallib/localdb"
)

type HealthDb struct {
	db *localdb.DB
}

func NewHealthDb(db *localdb.DB) HealthDb {
	return HealthDb{db: db}
}

func (d *HealthDb) GetHealth(ctx context.Context) error {
	err := d.db.Ping(ctx)
	if err != nil {
		return err
	}

	return nil
}
