package health

import (
	"context"
	"simpleforge/app/health/query"
	"simpleforge/locallib/lendpoint"
)

type DbHealthQuery interface {
	Execute(ctx context.Context) (query.DbHealthResponse, error)
}

type DbResponse struct {
	Status string `json:"status" example:"ok"`
}

func NewGetDbHealth(dbHealthQuery DbHealthQuery) lendpoint.Config {
	handler := func(ctx context.Context, _ lendpoint.Request[any]) (DbResponse, error) {
		status, err := dbHealthQuery.Execute(ctx)
		if err != nil {
			return DbResponse{}, err
		}

		return DbResponse{
			Status: status.Status,
		}, nil
	}

	return lendpoint.HandlerConfig[any, DbResponse]{
		Path:    "/db_health",
		Method:  lendpoint.GET,
		Handler: handler,
	}
}
