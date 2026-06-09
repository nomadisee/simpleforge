package cmd

import (
	"context"
	"simpleforge/domain/leaderboard"
	"simpleforge/domain/metric"
	"simpleforge/domain/ranking"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
	"strings"
	"time"

	"github.com/google/uuid"
)

type StatsRepo interface {
	GetStats(ctx context.Context) ([]metric.Stat, error)
}

type AttributesRepo interface {
	GetAttributes(ctx context.Context) ([]metric.Attribute, error)
}

type BoardRepo interface {
	InsertBoard(ctx context.Context, board leaderboard.Board) (leaderboard.Board, error)
}

type CreateBoardFactorInput struct {
	Coefficient *float64
	StatName    string
	Exponent    *float64
}

type CreateBoardTermInput struct {
	Factors []CreateBoardFactorInput
}

type CreateCreateBoardFormulaInput struct {
	Terms []CreateBoardTermInput
}

type CreateBoardColumnInput struct {
	Type string
	Name string
}

type CreateBoardInput struct {
	Name                  string
	Columns               []CreateBoardColumnInput
	RankingAttributeNames []string
	Formula               CreateCreateBoardFormulaInput
	StartDate             time.Time
	EndDate               *time.Time
	LowestWins            bool
}

type CreateBoardFactorOutput struct {
	Coefficient float64
	StatName    string
	Exponent    float64
}

type CreateBoardTermOutput struct {
	Factors []CreateBoardFactorOutput
}

type CreateBoardFormulaOutput struct {
	Terms []CreateBoardTermOutput
}

type CreateBoardColumnOutput struct {
	Type string
	Name string
}

type CreateBoardOutput struct {
	Id                uuid.UUID
	Name              string
	Columns           []CreateBoardColumnOutput
	Formula           CreateBoardFormulaOutput
	RankingAttributes []string
	StartDate         time.Time
	EndDate           *time.Time
	LowestWins        bool
}

type CreateBoardCmd struct {
	statsRepo      StatsRepo
	attributesRepo AttributesRepo
	boardRepo      BoardRepo
}

func NewCreateBoardCmd(statsRepo StatsRepo, attributesRepo AttributesRepo, boardRepo BoardRepo) CreateBoardCmd {
	return CreateBoardCmd{
		statsRepo:      statsRepo,
		attributesRepo: attributesRepo,
		boardRepo:      boardRepo,
	}
}

func (c CreateBoardCmd) Execute(ctx context.Context, input CreateBoardInput) (CreateBoardOutput, error) {
	var board leaderboard.Board

	// New Board

	board, err := leaderboard.NewBoard(
		leaderboard.NewBoardDto{
			Name: input.Name,
			Columns: localslice.Map(input.Columns, func(c CreateBoardColumnInput) leaderboard.ColumnDto {
				return leaderboard.ColumnDto{
					ColumnType: c.Type,
					Name:       c.Name,
				}
			}),
			Formula: ranking.NewFormulaDto{
				Terms: localslice.Map(input.Formula.Terms, func(t CreateBoardTermInput) ranking.NewTermDto {
					return ranking.NewTermDto{
						Factors: localslice.Map(t.Factors, func(f CreateBoardFactorInput) ranking.NewFactorDto {
							return ranking.NewFactorDto{
								Coefficient: f.Coefficient,
								Stat:        f.StatName,
								Exponent:    f.Exponent,
							}
						}),
					}
				}),
			},
			StartDate:  input.StartDate,
			EndDate:    input.EndDate,
			LowestWins: input.LowestWins,
		},
	)
	if err != nil {
		return CreateBoardOutput{}, err
	}

	err = localctx.WithinTx(ctx, func(ctx context.Context) error {

		// Validate Board

		allStats, err := c.statsRepo.GetStats(ctx)
		if err != nil {
			return err
		}

		allAttributes, err := c.attributesRepo.GetAttributes(ctx)
		if err != nil {
			return err
		}

		statNames := localslice.Map(board.Formula().Stats(), func(s ranking.Stat) string {
			return s.String()
		})

		var attributeNames []string

		for _, column := range board.Columns() {
			if column.IsAttribute() {
				attributeNames = append(attributeNames, column.Name().String())
			} else if column.IsStat() {
				statNames = append(statNames, column.Name().String())
			} else {
				localerr.Validationf("unknown column type for %q", column.ColumnType().String())
			}
		}

		statNames = localslice.Deduplicate(statNames)
		attributeNames = localslice.Deduplicate(attributeNames)

		if missingStats := localslice.Missing(localslice.Map(allStats, func(s metric.Stat) string {
			return s.Name().String()
		}), statNames); len(missingStats) > 0 {
			return localerr.Validationf("stats %q do not exist", strings.Join(missingStats, ", "))
		}

		if missingAttributes := localslice.Missing(localslice.Map(allAttributes, func(s metric.Attribute) string {
			return s.Name().String()
		}), attributeNames); len(missingAttributes) > 0 {
			return localerr.Validationf("stats %q do not exist", strings.Join(missingAttributes, ", "))
		}

		// Insert Board

		board, err = c.boardRepo.InsertBoard(ctx, board)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return CreateBoardOutput{}, err
	}

	boardDto := board.Dto()

	return CreateBoardOutput{
		Id:   board.Id().UUID(),
		Name: board.Name().String(),
		Columns: localslice.Map(
			board.Columns(), func(column leaderboard.Column) CreateBoardColumnOutput {
				return CreateBoardColumnOutput{
					Type: column.ColumnType().String(),
					Name: column.Name().String(),
				}
			},
		),
		Formula: CreateBoardFormulaOutput{
			Terms: localslice.Map(
				boardDto.Formula.Terms,
				func(dto ranking.TermDto) CreateBoardTermOutput {
					return CreateBoardTermOutput{
						Factors: localslice.Map(
							dto.Factors,
							func(factor ranking.FactorDto) CreateBoardFactorOutput {
								return CreateBoardFactorOutput{
									Coefficient: factor.Coefficient,
									StatName:    factor.Stat,
									Exponent:    factor.Exponent,
								}
							},
						),
					}
				},
			),
		},
		StartDate:  board.TimeRange().StartTime(),
		EndDate:    board.TimeRange().EndTime(),
		LowestWins: boardDto.LowestWins,
	}, nil
}
