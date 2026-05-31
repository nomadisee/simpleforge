package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/query"
	"simpleforge/locallib/localendpoint"
	"simpleforge/locallib/localslice"
)

type GetStatsQuery interface {
	Execute(ctx context.Context) (query.GetStatsOutput, error)
}

type GetStatsResponse struct {
	Stats []GetStatByNameResponse `json:"stats"`
}

func NewGetStats(getStatsQuery GetStatsQuery) localendpoint.Config {
	handler := func(ctx context.Context, _ localendpoint.Request[any]) (GetStatsResponse, error) {
		response, err := getStatsQuery.Execute(ctx)
		if err != nil {
			return GetStatsResponse{}, err
		}

		return GetStatsResponse{
			Stats: localslice.Map(
				response.Stats,
				func(output query.GetStatByNameOutput) GetStatByNameResponse {
					return GetStatOutputToGetStatResponse(output)
				},
			),
		}, nil
	}

	return localendpoint.HandlerConfig[any, GetStatsResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/stats", localendpoint.Tenant)),
		Method:  localendpoint.GET,
		Handler: handler,
	}
}

func GetStatOutputToGetStatResponse(response query.GetStatByNameOutput) GetStatByNameResponse {
	return GetStatByNameResponse{
		Id:   response.Id,
		Name: response.Name,
		Min:  response.Min,
		Max:  response.Max,
	}
}
