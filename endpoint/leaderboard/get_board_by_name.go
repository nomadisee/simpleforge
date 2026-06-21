package leaderboard

import (
	"context"
	"fmt"
	"simpleforge/app/leaderboard/query"
	"simpleforge/locallib/lendpoint"
	"simpleforge/locallib/lslice"

	"github.com/google/uuid"
)

type GetBoardQuery interface {
	Execute(ctx context.Context, input query.GetBoardInput) (query.GetBoardOutput, error)
}

type GetBoardResponse struct {
	Id         uuid.UUID                `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Disabled   bool                     `json:"disabled" example:"false"`
	Name       string                   `json:"name" example:"points"`
	Columns    []GetBoardColumnResponse `json:"columns"`
	Formula    GetBoardFormulaResponse  `json:"formula"`
	StartDate  string                   `json:"start_date" example:"2026-01-01T00:00:00Z"`
	EndDate    *string                  `json:"end_date,omitempty" example:"2026-03-01T00:00:00Z"`
	LowestWins bool                     `json:"lowest_wins" example:"false"`
}

type GetBoardColumnResponse struct {
	ColumnType string  `json:"column_type" example:"stat"`
	Name       string  `json:"name" example:"points"`
	Label      string  `json:"label,omitempty" example:"Points"`
	Aggregator *string `json:"aggregator,omitempty" example:"avg"`
}

type GetBoardFormulaResponse struct {
	Root GetBoardExpressionResponse `json:"root"`
}

type GetBoardExpressionResponse struct {
	Operator   *string                      `json:"operator,omitempty" example:"add"`
	Args       []GetBoardExpressionResponse `json:"args,omitempty"`
	Stat       *string                      `json:"stat,omitempty" example:"kills"`
	Aggregator *string                      `json:"aggregator,omitempty" example:"avg"`
	Constant   *float64                     `json:"constant,omitempty" example:"1"`
}

func NewGetBoard(getBoardQuery GetBoardQuery) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[any]) (GetBoardResponse, error) {
		name := lendpoint.MustQueryParam[string](r.Params(), lendpoint.BoardName)

		response, err := getBoardQuery.Execute(
			ctx,
			query.GetBoardInput{
				Name: name,
			},
		)
		if err != nil {
			return GetBoardResponse{}, err
		}

		return getBoardOutputToResponse(response), nil
	}

	return lendpoint.HandlerConfig[any, GetBoardResponse]{
		Path: lendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/leaderboard", lendpoint.Tenant),
		),
		Method:  lendpoint.GET,
		Handler: handler,
	}.WithQueryParams(
		lendpoint.BoardName,
	)
}

func getBoardOutputToResponse(output query.GetBoardOutput) GetBoardResponse {
	return GetBoardResponse{
		Id:         output.Id,
		Disabled:   output.Disabled,
		Name:       output.Name,
		Columns:    getBoardColumnOutputsToResponses(output.Columns),
		Formula:    getBoardFormulaOutputToResponse(output.Formula),
		StartDate:  output.StartDate,
		EndDate:    output.EndDate,
		LowestWins: output.LowestWins,
	}
}

func getBoardColumnOutputsToResponses(outputs []query.GetBoardColumnOutput) []GetBoardColumnResponse {
	return lslice.Map(outputs, getBoardColumnOutputToResponse)
}

func getBoardColumnOutputToResponse(output query.GetBoardColumnOutput) GetBoardColumnResponse {
	return GetBoardColumnResponse{
		ColumnType: output.ColumnType,
		Name:       output.Name,
		Label:      output.Label,
		Aggregator: output.Aggregator,
	}
}

func getBoardFormulaOutputToResponse(output query.GetBoardFormulaOutput) GetBoardFormulaResponse {
	return GetBoardFormulaResponse{
		Root: getBoardExpressionOutputToResponse(output.Root),
	}
}

func getBoardExpressionOutputToResponse(output query.GetBoardExpressionOutput) GetBoardExpressionResponse {
	if output.Stat != nil {
		return GetBoardExpressionResponse{
			Stat:       output.Stat,
			Aggregator: output.StatAggregator,
		}
	}

	if output.Constant != nil {
		return GetBoardExpressionResponse{
			Constant: output.Constant,
		}
	}

	return GetBoardExpressionResponse{
		Operator: output.Operator,
		Args: lslice.Map(output.Args, func(arg query.GetBoardExpressionOutput) GetBoardExpressionResponse {
			return getBoardExpressionOutputToResponse(arg)
		}),
	}
}
