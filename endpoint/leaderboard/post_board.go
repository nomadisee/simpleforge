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

type PostBoardFactorRequest struct {
	Coefficient *float64 `json:"coefficient"`
	StatName    string   `json:"stat_name"`
	Exponent    *float64 `json:"exponent"`
}

type PostBoardTermRequest struct {
	Factors []PostBoardFactorRequest `json:"factors"`
}

type PostBoardFormulaRequest struct {
	Terms []PostBoardTermRequest `json:"terms"`
}

type PostBoardColumnRequest struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

type PostBoardRequest struct {
	Name       string                   `json:"name"`
	Columns    []PostBoardColumnRequest `json:"columns"`
	Formula    PostBoardFormulaRequest  `json:"formula"`
	StartDate  time.Time                `json:"start_date"`
	EndDate    *time.Time               `json:"end_date"`
	LowestWins bool                     `json:"lowest_wins"`
}

type PostBoardFactorResponse struct {
	Coefficient float64 `json:"coefficient"`
	StatName    string  `json:"stat_name"`
	Exponent    float64 `json:"exponent"`
}

type PostBoardTermResponse struct {
	Factors []PostBoardFactorResponse `json:"factors"`
}

type PostBoardFormulaResponse struct {
	Terms []PostBoardTermResponse `json:"terms"`
}

type PostBoardColumnResponse struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

type PostBoardResponse struct {
	Id         uuid.UUID                 `json:"id"`
	Name       string                    `json:"name"`
	Columns    []PostBoardColumnResponse `json:"columns"`
	Formula    PostBoardFormulaResponse  `json:"formula"`
	StartDate  time.Time                 `json:"start_date"`
	EndDate    *time.Time                `json:"end_date"`
	LowestWins bool                      `json:"lowest_wins"`
}

func NewPostBoard(createBoardCommand CreateBoardCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[PostBoardRequest]) (PostBoardResponse, error) {
		response, err := createBoardCommand.Execute(
			ctx,
			cmd.CreateBoardInput{
				Name: r.Body.Name,
				Columns: localslice.Map(r.Body.Columns, func(c PostBoardColumnRequest) cmd.CreateBoardColumnInput {
					return cmd.CreateBoardColumnInput{
						Type: c.Type,
						Name: c.Name,
					}
				}),
				Formula: cmd.CreateCreateBoardFormulaInput{
					Terms: localslice.Map(r.Body.Formula.Terms, func(t PostBoardTermRequest) cmd.CreateBoardTermInput {
						return cmd.CreateBoardTermInput{
							Factors: localslice.Map(t.Factors, func(f PostBoardFactorRequest) cmd.CreateBoardFactorInput {
								return cmd.CreateBoardFactorInput{
									Coefficient: f.Coefficient,
									StatName:    f.StatName,
									Exponent:    f.Exponent,
								}
							}),
						}
					}),
				},
				StartDate:  r.Body.StartDate,
				EndDate:    r.Body.EndDate,
				LowestWins: r.Body.LowestWins,
			},
		)
		if err != nil {
			return PostBoardResponse{}, err
		}

		return PostBoardResponse{
			Id:   response.Id,
			Name: response.Name,
			Columns: localslice.Map(response.Columns, func(c cmd.CreateBoardColumnOutput) PostBoardColumnResponse {
				return PostBoardColumnResponse{
					Type: c.Type,
					Name: c.Name,
				}
			}),
			Formula: PostBoardFormulaResponse{
				Terms: localslice.Map(response.Formula.Terms, func(t cmd.CreateBoardTermOutput) PostBoardTermResponse {
					return PostBoardTermResponse{
						Factors: localslice.Map(t.Factors, func(f cmd.CreateBoardFactorOutput) PostBoardFactorResponse {
							return PostBoardFactorResponse{
								Coefficient: f.Coefficient,
								StatName:    f.StatName,
								Exponent:    f.Exponent,
							}
						}),
					}
				}),
			},
			StartDate:  response.StartDate,
			EndDate:    response.EndDate,
			LowestWins: response.LowestWins,
		}, nil
	}

	return localendpoint.HandlerConfig[PostBoardRequest, PostBoardResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/leaderboard", localendpoint.Tenant)),
		Method:  localendpoint.POST,
		Handler: handler,
	}
}
