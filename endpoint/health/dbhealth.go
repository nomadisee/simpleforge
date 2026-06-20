package health

import (
	"context"
	"simpleforge/app/health/query"
	"simpleforge/locallib/localendpoint"
)

type DbHealthQuery interface {
	Execute(ctx context.Context) (query.DbHealthResponse, error)
}

type DbResponse struct {
	Status string `json:"status" example:"ok"`
}

func NewGetDbHealth(dbHealthQuery DbHealthQuery) localendpoint.Config {
	handler := func(ctx context.Context, _ localendpoint.Request[any]) (DbResponse, error) {
		status, err := dbHealthQuery.Execute(ctx)
		if err != nil {
			return DbResponse{}, err
		}

		return DbResponse{
			Status: status.Status,
		}, nil
	}

	return localendpoint.HandlerConfig[any, DbResponse]{
		Path:    "/db_health",
		Method:  localendpoint.GET,
		Handler: handler,
	}
}
