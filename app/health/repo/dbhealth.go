package repo

import (
	"context"
	"simpleforge/locallib/locallog"
)

type DbHealthDb interface {
	GetHealth(ctx context.Context) error
}

type DbHealthRepo struct {
	db DbHealthDb
}

func NewDbHealthRepo(db DbHealthDb) DbHealthRepo {
	return DbHealthRepo{db: db}
}

func (r DbHealthRepo) GetHealth(ctx context.Context) error {
	logger := locallog.AppLogger(ctx, domain, "get_health")

	err := r.db.GetHealth(ctx)
	if err != nil {
		logger.Error("failed to get db health", locallog.ErrorKey, err)
		return err
	}

	return nil
}
