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
	RankingOrder          *string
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
	RankingOrder      string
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
			RankingAttributes: localslice.Map(input.RankingAttributeNames, func(a string) leaderboard.ColumnDto {
				return leaderboard.ColumnDto{
					ColumnType: leaderboard.AttributeColumn.String(),
					Name:       a,
				}
			}),
			StartDate:    input.StartDate,
			EndDate:      input.EndDate,
			RankingOrder: input.RankingOrder,
		},
	)
	if err != nil {
		return CreateBoardOutput{}, err
	}

	localctx.WithinTx(ctx, func(ctx context.Context) error {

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

		attributeNames := localslice.Map(board.RankingAttributes(), func(a leaderboard.Column) string {
			return a.Name().String()
		})

		for _, column := range board.Columns() {
			if column.IsRankingAttribute() {
				attributeNames = append(attributeNames, column.Name().String())
			} else if column.IsRankingStat() {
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
		RankingAttributes: localslice.Map(
			boardDto.RankingAttributes,
			func(attr leaderboard.ColumnDto) string {
				return attr.Name
			},
		),
		StartDate:    board.TimeRange().StartTime(),
		EndDate:      board.TimeRange().EndTime(),
		RankingOrder: boardDto.RankingOrder,
	}, nil
}
