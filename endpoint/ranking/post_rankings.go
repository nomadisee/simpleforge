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

type PostRankingsRequest struct {
	Name   string                     `json:"name" example:"points"`
	Filter *PostRankingsFilterRequest `json:"filter,omitempty"`
}

type PostRankingsFilterRequest struct {
	AttributeFilters [][]PostRankingsAttributeFilterRequest `json:"attribute_filters,omitempty"`
	StatFilters      []PostRankingsStatFilterRequest        `json:"stat_filters,omitempty"`
	Pagination       *PostRankingsPaginationRequest         `json:"pagination,omitempty"`
	Percentile       *int                                   `json:"percentile,omitempty" example:"100"`
}

type PostRankingsAttributeFilterRequest struct {
	Name       string `json:"name" example:"points"`
	OptionName string `json:"option_name" example:"gold"`
}

type PostRankingsStatFilterRequest struct {
	Name string   `json:"name" example:"points"`
	Min  *float64 `json:"min,omitempty" example:"0"`
	Max  *float64 `json:"max,omitempty" example:"100"`
}

type PostRankingsPaginationRequest struct {
	Limit  int `json:"limit" example:"25"`
	Offset int `json:"offset" example:"0"`
}

type PostRankingColumnResponse struct {
	ColumnType string `json:"column_type" example:"stat"`
	Name       string `json:"name" example:"points"`
	Value      any    `json:"value"`
}

type PostRankingResponse struct {
	Rank        int                         `json:"rank" example:"1"`
	PlayerCount int                         `json:"player_count" example:"7"`
	PlayerId    uuid.UUID                   `json:"player_id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	PlayerName  string                      `json:"player_name" example:"Zec"`
	RankScore   float64                     `json:"rank_score" example:"42"`
	Columns     []PostRankingColumnResponse `json:"columns"`
}

type PostRankingsResponse struct {
	Rankings []PostRankingResponse `json:"rankings"`
}

func NewPostRankings(getRankingsQuery GetRankingsQuery) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[PostRankingsRequest]) (PostRankingsResponse, error) {
		response, err := getRankingsQuery.Execute(
			ctx,
			query.GetRankingsInput{
				Name:   r.Body.Name,
				Filter: postRankingsFilterRequestToInput(r.Body.Filter),
			},
		)
		if err != nil {
			return PostRankingsResponse{}, err
		}

		return pgetRankingsOutputToResponse(response), nil
	}

	return localendpoint.HandlerConfig[PostRankingsRequest, PostRankingsResponse]{
		Path: localendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/ranking", localendpoint.Tenant),
		),
		Method:  localendpoint.POST,
		Handler: handler,
	}
}

func postRankingsFilterRequestToInput(
	request *PostRankingsFilterRequest,
) *query.GetRankingsFilterInput {
	if request == nil {
		return nil
	}

	return &query.GetRankingsFilterInput{
		AttributeFilters: postRankingsAttributeFilterRequestsToInputs(request.AttributeFilters),
		StatFilters:      localslice.Map(request.StatFilters, postRankingsStatFilterRequestToInput),
		Pagination:       postRankingsPaginationRequestToInput(request.Pagination),
		Percentile:       request.Percentile,
	}
}

func postRankingsAttributeFilterRequestsToInputs(
	requests [][]PostRankingsAttributeFilterRequest,
) [][]query.GetRankingsAttributeFilterInput {
	if len(requests) == 0 {
		return nil
	}

	attributeFilters := make([][]query.GetRankingsAttributeFilterInput, 0, len(requests))
	for _, requestGroup := range requests {
		attributeFilters = append(
			attributeFilters,
			localslice.Map(requestGroup, postRankingsAttributeFilterRequestToInput),
		)
	}

	return attributeFilters
}

func postRankingsAttributeFilterRequestToInput(
	request PostRankingsAttributeFilterRequest,
) query.GetRankingsAttributeFilterInput {
	return query.GetRankingsAttributeFilterInput{
		Name:       request.Name,
		OptionName: request.OptionName,
	}
}

func postRankingsStatFilterRequestToInput(
	request PostRankingsStatFilterRequest,
) query.GetRankingsStatFilterInput {
	return query.GetRankingsStatFilterInput{
		Name: request.Name,
		Min:  request.Min,
		Max:  request.Max,
	}
}

func postRankingsPaginationRequestToInput(
	request *PostRankingsPaginationRequest,
) *query.GetRankingsPaginationInput {
	if request == nil {
		return nil
	}

	return &query.GetRankingsPaginationInput{
		Limit:  request.Limit,
		Offset: request.Offset,
	}
}

func pgetRankingsOutputToResponse(output query.GetRankingsOutput) PostRankingsResponse {
	return PostRankingsResponse{
		Rankings: localslice.Map(output.Rankings, getRankingOutputToResponse),
	}
}

func getRankingOutputToResponse(output query.GetRankingOutput) PostRankingResponse {
	return PostRankingResponse{
		Rank:        output.Rank,
		PlayerCount: output.PlayerCount,
		PlayerId:    output.PlayerId,
		PlayerName:  output.PlayerName,
		RankScore:   output.RankScore,
		Columns:     localslice.Map(output.Columns, getRankingColumnOutputToResponse),
	}
}

func getRankingColumnOutputToResponse(output query.GetRankingColumnOutput) PostRankingColumnResponse {
	return PostRankingColumnResponse{
		ColumnType: output.ColumnType,
		Name:       output.Name,
		Value:      output.Value,
	}
}
