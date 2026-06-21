package query

import (
	"context"
	"simpleforge/locallib/llog"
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
	logger := llog.AppLogger(ctx, domain, "get_db_health")
	logger.Info("get db health started")

	err := q.dbHealthRepo.GetHealth(ctx)
	if err != nil {
		return DbHealthResponse{}, err
	}

	output := DbHealthResponse{
		Status: "ok",
	}

	logger.Info(
		"get db health completed",
		"status", output.Status,
		llog.DurationMsKey, llog.RequestDurationMs(ctx),
	)
	logger.Debug("output", llog.StructKey, output)

	return output, nil
}
