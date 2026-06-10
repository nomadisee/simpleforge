package leaderboard

import (
	"context"
	"fmt"
	"simpleforge/app/leaderboard/query"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type GetBoardQuery interface {
	Execute(ctx context.Context, input query.GetBoardInput) (query.GetBoardOutput, error)
}

type GetBoardResponse struct {
	Id         uuid.UUID                `json:"id"`
	Name       string                   `json:"name"`
	Columns    []GetBoardColumnResponse `json:"columns"`
	Formula    GetBoardFormulaResponse  `json:"formula"`
	StartDate  string                   `json:"start_date"`
	EndDate    *string                  `json:"end_date"`
	LowestWins bool                     `json:"lowest_wins"`
}

type GetBoardColumnResponse struct {
	ColumnType string `json:"column_type"`
	Name       string `json:"name"`
}

type GetBoardFormulaResponse struct {
	Terms []GetBoardTermResponse `json:"terms"`
}

type GetBoardTermResponse struct {
	Factors []GetBoardFactorResponse `json:"factors"`
}

type GetBoardFactorResponse struct {
	Coefficient float64 `json:"coefficient"`
	Stat        string  `json:"stat"`
	Exponent    float64 `json:"exponent"`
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
		Name:       output.Name,
		Columns:    getBoardColumnOutputsToResponses(output.Columns),
		Formula:    getBoardFormulaOutputToResponse(output.Formula),
		StartDate:  output.StartDate,
		EndDate:    output.EndDate,
		LowestWins: output.LowestWins,
	}
}

func getBoardColumnOutputsToResponses(outputs []query.GetBoardColumnOutput) []GetBoardColumnResponse {
	responses := make([]GetBoardColumnResponse, 0, len(outputs))
	for _, output := range outputs {
		responses = append(responses, getBoardColumnOutputToResponse(output))
	}
	return responses
}

func getBoardColumnOutputToResponse(output query.GetBoardColumnOutput) GetBoardColumnResponse {
	return GetBoardColumnResponse{
		ColumnType: output.ColumnType,
		Name:       output.Name,
	}
}

func getBoardFormulaOutputToResponse(output query.GetBoardFormulaOutput) GetBoardFormulaResponse {
	return GetBoardFormulaResponse{
		Terms: getBoardTermOutputsToResponses(output.Terms),
	}
}

func getBoardTermOutputsToResponses(outputs []query.GetBoardTermOutput) []GetBoardTermResponse {
	responses := make([]GetBoardTermResponse, 0, len(outputs))
	for _, output := range outputs {
		responses = append(responses, getBoardTermOutputToResponse(output))
	}
	return responses
}

func getBoardTermOutputToResponse(output query.GetBoardTermOutput) GetBoardTermResponse {
	return GetBoardTermResponse{
		Factors: getBoardFactorOutputsToResponses(output.Factors),
	}
}

func getBoardFactorOutputsToResponses(outputs []query.GetBoardFactorOutput) []GetBoardFactorResponse {
	responses := make([]GetBoardFactorResponse, 0, len(outputs))
	for _, output := range outputs {
		responses = append(responses, getBoardFactorOutputToResponse(output))
	}
	return responses
}

func getBoardFactorOutputToResponse(output query.GetBoardFactorOutput) GetBoardFactorResponse {
	return GetBoardFactorResponse{
		Coefficient: output.Coefficient,
		Stat:        output.Stat,
		Exponent:    output.Exponent,
	}
}
