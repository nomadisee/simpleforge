package query

import (
	"context"
	"simpleforge/locallib/locallog"
)

type DbHealthRepo interface {
	GetHealth(ctx context.Context) error
}

type DbHealthQuery struct {
	dbHealthRepo DbHealthRepo
}

type DbHealthResponse struct {
	Status string
}

func NewDbHealthQuery(dbHealthRepo DbHealthRepo) DbHealthQuery {
	return DbHealthQuery{
		dbHealthRepo: dbHealthRepo,
	}
}

func (q DbHealthQuery) Execute(ctx context.Context) (DbHealthResponse, error) {
	logger := locallog.AppLogger(ctx, domain, "get_db_health")
	logger.Info("get db health started")

	err := q.dbHealthRepo.GetHealth(ctx)
	if err != nil {
		return DbHealthResponse{}, err
	}

	return DbHealthResponse{
		Status: "ok",
	}, nil
}
