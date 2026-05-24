package db

import (
	"context"

	"github.com/jackc/pgx"
)

type HealthDb struct {
	conn *pgx.Conn
}

func NewHealthDb(db *pgx.Conn) HealthDb {
	return HealthDb{conn: db}
}

func (db *HealthDb) GetHealth(ctx context.Context) error {
	err := db.conn.Ping(ctx)
	if err != nil {
		return err
	}

	return nil
}
