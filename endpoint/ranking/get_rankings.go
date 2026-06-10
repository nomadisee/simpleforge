package ranking

import (
	"context"
	"fmt"
	"simpleforge/app/ranking/query"
	"simpleforge/locallib/localendpoint"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type GetRankingsQuery interface {
	Execute(ctx context.Context, input query.GetRankingsInput) (query.GetRankingsOutput, error)
}

type GetRankingColumnResponse struct {
	ColumnType string `json:"column_type"`
	Name       string `json:"name"`
	Value      any    `json:"value"`
}

type GetRankingResponse struct {
	Rank       int                        `json:"rank"`
	PlayerId   uuid.UUID                  `json:"player_id"`
	PlayerName string                     `json:"player_name"`
	RankScore  float64                    `json:"rank_score"`
	Columns    []GetRankingColumnResponse `json:"columns"`
}

type GetRankingsResponse struct {
	Rankings []GetRankingResponse `json:"rankings"`
}

func NewGetRankings(getRankingsQuery GetRankingsQuery) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (GetRankingsResponse, error) {
		name := localendpoint.MustQueryParam[string](r.Params(), localendpoint.BoardName)

		response, err := getRankingsQuery.Execute(
			ctx,
			query.GetRankingsInput{
				Name: name,
			},
		)
		if err != nil {
			return GetRankingsResponse{}, err
		}

		return getRankingsOutputToResponse(response), nil
	}

	return localendpoint.HandlerConfig[any, GetRankingsResponse]{
		Path: localendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/ranking", localendpoint.Tenant),
		),
		Method:  localendpoint.GET,
		Handler: handler,
	}.WithQueryParams(
		localendpoint.BoardName,
	)
}

func getRankingsOutputToResponse(output query.GetRankingsOutput) GetRankingsResponse {
	return GetRankingsResponse{
		Rankings: localslice.Map(output.Rankings, getRankingOutputToResponse),
	}
}

func getRankingOutputToResponse(output query.GetRankingOutput) GetRankingResponse {
	return GetRankingResponse{
		Rank:       output.Rank,
		PlayerId:   output.PlayerId,
		PlayerName: output.PlayerName,
		RankScore:  output.RankScore,
		Columns:    localslice.Map(output.Columns, getRankingColumnOutputToResponse),
	}
}

func getRankingColumnOutputToResponse(output query.GetRankingColumnOutput) GetRankingColumnResponse {
	return GetRankingColumnResponse{
		ColumnType: output.ColumnType,
		Name:       output.Name,
		Value:      output.Value,
	}
}
