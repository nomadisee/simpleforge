package leaderboard

import (
	"context"
	"fmt"
	"simpleforge/app/leaderboard/query"
	"simpleforge/locallib/localendpoint"
	"simpleforge/locallib/localslice"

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
	ColumnType string `json:"column_type" example:"stat"`
	Name       string `json:"name" example:"points"`
}

type GetBoardFormulaResponse struct {
	Root GetBoardExpressionResponse `json:"root"`
}

type GetBoardExpressionResponse struct {
	Operator *string                      `json:"operator,omitempty" example:"add"`
	Args     []GetBoardExpressionResponse `json:"args,omitempty"`
	Stat     *string                      `json:"stat,omitempty" example:"kills"`
	Constant *float64                     `json:"constant,omitempty" example:"1"`
}

func NewGetBoard(getBoardQuery GetBoardQuery) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (GetBoardResponse, error) {
		name := localendpoint.MustQueryParam[string](r.Params(), localendpoint.BoardName)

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

	return localendpoint.HandlerConfig[any, GetBoardResponse]{
		Path: localendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/leaderboard", localendpoint.Tenant),
		),
		Method:  localendpoint.GET,
		Handler: handler,
	}.WithQueryParams(
		localendpoint.BoardName,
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
	return localslice.Map(outputs, getBoardColumnOutputToResponse)
}

func getBoardColumnOutputToResponse(output query.GetBoardColumnOutput) GetBoardColumnResponse {
	return GetBoardColumnResponse{
		ColumnType: output.ColumnType,
		Name:       output.Name,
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
			Stat: output.Stat,
		}
	}

	if output.Constant != nil {
		return GetBoardExpressionResponse{
			Constant: output.Constant,
		}
	}

	return GetBoardExpressionResponse{
		Operator: output.Operator,
		Args: localslice.Map(output.Args, func(arg query.GetBoardExpressionOutput) GetBoardExpressionResponse {
			return getBoardExpressionOutputToResponse(arg)
		}),
	}
}
