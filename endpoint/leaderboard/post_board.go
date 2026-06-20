package leaderboard

import (
	"context"
	"fmt"
	"simpleforge/app/leaderboard/cmd"
	"simpleforge/locallib/localendpoint"
	"simpleforge/locallib/localslice"
	"time"

	"github.com/google/uuid"
)

type CreateBoardCommand interface {
	Execute(ctx context.Context, input cmd.CreateBoardInput) (cmd.CreateBoardOutput, error)
}

type PostBoardExpressionRequest struct {
	Operator       *string                      `json:"operator,omitempty"`
	Args           []PostBoardExpressionRequest `json:"args,omitempty"`
	Stat           *string                      `json:"stat,omitempty" example:"kills"`
	StatAggregator *string                      `json:"stat_aggregator,omitempty" example:"avg"`
	Constant       *float64                     `json:"constant,omitempty"`
}

type PostBoardFormulaRequest struct {
	Root PostBoardExpressionRequest `json:"root"`
}

type PostBoardColumnRequest struct {
	Type       string  `json:"type" example:"stat"`
	Name       string  `json:"name" example:"points"`
	Label      *string `json:"label,omitempty" example:"Points"`
	Aggregator *string `json:"aggregator,omitempty" example:"avg"`
}

type PostBoardRequest struct {
	Name       string                   `json:"name" example:"points"`
	Columns    []PostBoardColumnRequest `json:"columns"`
	Formula    PostBoardFormulaRequest  `json:"formula"`
	StartDate  time.Time                `json:"start_date" example:"2026-01-01T00:00:00Z"`
	EndDate    *time.Time               `json:"end_date,omitempty" example:"2026-03-01T00:00:00Z"`
	LowestWins bool                     `json:"lowest_wins" example:"false"`
}

type PostBoardExpressionResponse struct {
	Operator       *string                       `json:"operator,omitempty"`
	Args           []PostBoardExpressionResponse `json:"args,omitempty"`
	Stat           *string                       `json:"stat,omitempty" example:"kills"`
	StatAggregator *string                       `json:"stat_aggregator,omitempty" example:"avg"`
	Constant       *float64                      `json:"constant,omitempty"`
}

type PostBoardFormulaResponse struct {
	Root PostBoardExpressionResponse `json:"root"`
}

type PostBoardColumnResponse struct {
	Type       string  `json:"type" example:"stat"`
	Name       string  `json:"name" example:"points"`
	Label      string  `json:"label,omitempty" example:"Points"`
	Aggregator *string `json:"aggregator,omitempty" example:"avg"`
}

type PostBoardResponse struct {
	Id         uuid.UUID                 `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Name       string                    `json:"name" example:"points"`
	Columns    []PostBoardColumnResponse `json:"columns"`
	Formula    PostBoardFormulaResponse  `json:"formula"`
	StartDate  time.Time                 `json:"start_date" example:"2026-01-01T00:00:00Z"`
	EndDate    *time.Time                `json:"end_date,omitempty" example:"2026-03-01T00:00:00Z"`
	LowestWins bool                      `json:"lowest_wins" example:"false"`
}

func NewPostBoard(createBoardCommand CreateBoardCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[PostBoardRequest]) (PostBoardResponse, error) {
		response, err := createBoardCommand.Execute(
			ctx,
			cmd.CreateBoardInput{
				Name: r.Body.Name,
				Columns: localslice.Map(r.Body.Columns, func(c PostBoardColumnRequest) cmd.CreateBoardColumnInput {
					return cmd.CreateBoardColumnInput{
						Type:       c.Type,
						Name:       c.Name,
						Label:      c.Label,
						Aggregator: c.Aggregator,
					}
				}),
				Formula:    r.Body.Formula.toCmdInput(),
				StartDate:  r.Body.StartDate,
				EndDate:    r.Body.EndDate,
				LowestWins: r.Body.LowestWins,
			},
		)
		if err != nil {
			return PostBoardResponse{}, err
		}

		return postBoardResponseFromCmdOutput(response), nil
	}

	return localendpoint.HandlerConfig[PostBoardRequest, PostBoardResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/leaderboard", localendpoint.Tenant)),
		Method:  localendpoint.POST,
		Handler: handler,
	}
}

func (r PostBoardFormulaRequest) toCmdInput() cmd.CreateBoardFormulaInput {
	return cmd.CreateBoardFormulaInput{
		Root: r.Root.toCmdInput(),
	}
}

func (r PostBoardExpressionRequest) toCmdInput() cmd.CreateBoardExpressionInput {
	return cmd.CreateBoardExpressionInput{
		Operator: r.Operator,
		Args: localslice.Map(r.Args, func(arg PostBoardExpressionRequest) cmd.CreateBoardExpressionInput {
			return arg.toCmdInput()
		}),
		Stat:     r.Stat,
		Constant: r.Constant,
	}
}

func postBoardResponseFromCmdOutput(output cmd.CreateBoardOutput) PostBoardResponse {
	return PostBoardResponse{
		Id:   output.Id,
		Name: output.Name,
		Columns: localslice.Map(output.Columns, func(c cmd.CreateBoardColumnOutput) PostBoardColumnResponse {
			return PostBoardColumnResponse{
				Type:       c.Type,
				Name:       c.Name,
				Label:      c.Label,
				Aggregator: c.Aggregator,
			}
		}),
		Formula:    postBoardFormulaResponseFromCmdOutput(output.Formula),
		StartDate:  output.StartDate,
		EndDate:    output.EndDate,
		LowestWins: output.LowestWins,
	}
}

func postBoardFormulaResponseFromCmdOutput(output cmd.CreateBoardFormulaOutput) PostBoardFormulaResponse {
	return PostBoardFormulaResponse{
		Root: postBoardExpressionResponseFromCmdOutput(output.Root),
	}
}

func postBoardExpressionResponseFromCmdOutput(output cmd.CreateBoardExpressionOutput) PostBoardExpressionResponse {
	return PostBoardExpressionResponse{
		Operator: output.Operator,
		Args: localslice.Map(output.Args, func(arg cmd.CreateBoardExpressionOutput) PostBoardExpressionResponse {
			return postBoardExpressionResponseFromCmdOutput(arg)
		}),
		Stat:     output.Stat,
		Constant: output.Constant,
	}
}
