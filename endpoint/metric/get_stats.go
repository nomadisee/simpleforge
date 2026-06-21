package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/query"
	"simpleforge/locallib/lendpoint"
	"simpleforge/locallib/lslice"
)

type GetStatsQuery interface {
	Execute(ctx context.Context) (query.GetStatsOutput, error)
}

type GetStatsResponse struct {
	Stats []GetStatByNameResponse `json:"stats"`
}

func NewGetStats(getStatsQuery GetStatsQuery) lendpoint.Config {
	handler := func(ctx context.Context, _ lendpoint.Request[any]) (GetStatsResponse, error) {
		response, err := getStatsQuery.Execute(ctx)
		if err != nil {
			return GetStatsResponse{}, err
		}

		return GetStatsResponse{
			Stats: lslice.Map(
				response.Stats,
				func(output query.GetStatByNameOutput) GetStatByNameResponse {
					return GetStatOutputToGetStatResponse(output)
				},
			),
		}, nil
	}

	return lendpoint.HandlerConfig[any, GetStatsResponse]{
		Path:    lendpoint.Path(fmt.Sprintf("/tenant/{%s}/stats", lendpoint.Tenant)),
		Method:  lendpoint.GET,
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
