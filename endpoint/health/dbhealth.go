package health

import (
	"context"
	"simpleforge/app/health/query"
	"simpleforge/libz/endpoint"
)

type DbHealthQuery interface {
	Execute(ctx context.Context) (query.DbHealthResponse, error)
}

type DbResponse struct {
	Status string `json:"status"`
}

func NewGetDbHealth(dbHealthQuery DbHealthQuery) endpoint.Endpoint {
	return endpoint.NewEndpoint(
		endpoint.Config{
			Path:   "/db_health",
			Method: endpoint.GET,
		},
		func(ctx context.Context, request any) (DbResponse, error) {
			status, err := dbHealthQuery.Execute(ctx)
			if err != nil {
				return DbResponse{}, err
			}

			return DbResponse{
				Status: status.Status,
			}, nil
		},
	)
}
