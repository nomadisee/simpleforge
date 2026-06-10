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

type CreateBoardExpressionInput struct {
	Operator *string
	Args     []CreateBoardExpressionInput
	Stat     *string
	Constant *float64
}

type CreateBoardFormulaInput struct {
	Root CreateBoardExpressionInput
}

// Backwards-compatible alias for the old typo'd type name while callers are updated.
type CreateCreateBoardFormulaInput = CreateBoardFormulaInput

type CreateBoardColumnInput struct {
	Type string
	Name string
}

type CreateBoardInput struct {
	Name                  string
	Columns               []CreateBoardColumnInput
	RankingAttributeNames []string
	Formula               CreateBoardFormulaInput
	StartDate             time.Time
	EndDate               *time.Time
	LowestWins            bool
}

type CreateBoardExpressionOutput struct {
	Operator *string
	Args     []CreateBoardExpressionOutput
	Stat     *string
	Constant *float64
}

type CreateBoardFormulaOutput struct {
	Root CreateBoardExpressionOutput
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

	err := localctx.WithinTx(ctx, func(ctx context.Context) error {
		allStats, err := c.statsRepo.GetStats(ctx)
		if err != nil {
			return err
		}

		allAttributes, err := c.attributesRepo.GetAttributes(ctx)
		if err != nil {
			return err
		}

		statsByName := mapStatsByName(allStats)

		attributesByName := mapAttributesByName(allAttributes)

		board, err = leaderboard.NewBoard(
			leaderboard.NewBoardDto{
				Name: input.Name,
				Columns: localslice.Map(input.Columns, func(c CreateBoardColumnInput) leaderboard.ColumnDto {
					return leaderboard.ColumnDto{
						ColumnType: c.Type,
						Name:       c.Name,
					}
				}),
				Formula:    input.Formula.toRankingDto(),
				StartDate:  input.StartDate,
				EndDate:    input.EndDate,
				LowestWins: input.LowestWins,
			},
			statsByName,
			attributesByName,
		)
		if err != nil {
			return err
		}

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
		Formula:           createBoardFormulaOutputFromDto(boardDto.Formula),
		RankingAttributes: append([]string{}, input.RankingAttributeNames...),
		StartDate:         board.TimeRange().StartTime(),
		EndDate:           board.TimeRange().EndTime(),
		LowestWins:        boardDto.LowestWins,
	}, nil
}

func (i CreateBoardFormulaInput) toRankingDto() ranking.NewFormulaDto {
	return ranking.NewFormulaDto{
		Root: i.Root.toRankingDto(),
	}
}

func (i CreateBoardExpressionInput) toRankingDto() ranking.NewExpressionDto {
	var operator *ranking.OperatorDto
	if i.Operator != nil {
		operatorDto := ranking.OperatorDto(*i.Operator)
		operator = &operatorDto
	}

	return ranking.NewExpressionDto{
		Operator: operator,
		Args: localslice.Map(i.Args, func(arg CreateBoardExpressionInput) ranking.NewExpressionDto {
			return arg.toRankingDto()
		}),
		Stat:     i.Stat,
		Constant: i.Constant,
	}
}

func createBoardFormulaOutputFromDto(dto ranking.FormulaDto) CreateBoardFormulaOutput {
	return CreateBoardFormulaOutput{
		Root: createBoardExpressionOutputFromDto(dto.Root),
	}
}

func createBoardExpressionOutputFromDto(dto ranking.ExpressionDto) CreateBoardExpressionOutput {
	var operator *string
	if dto.Operator != nil {
		operatorString := string(*dto.Operator)
		operator = &operatorString
	}

	return CreateBoardExpressionOutput{
		Operator: operator,
		Args: localslice.Map(dto.Args, func(arg ranking.ExpressionDto) CreateBoardExpressionOutput {
			return createBoardExpressionOutputFromDto(arg)
		}),
		Stat:     dto.Stat,
		Constant: dto.Constant,
	}
}

func mapStatsByName(stats []metric.Stat) map[string]metric.Stat {
	statsByName := make(map[string]metric.Stat, len(stats))
	for _, stat := range stats {
		statsByName[stat.Name().String()] = stat
	}

	return statsByName
}

func mapAttributesByName(attributes []metric.Attribute) map[string]metric.Attribute {
	attributesByName := make(map[string]metric.Attribute, len(attributes))
	for _, attribute := range attributes {
		attributesByName[attribute.Name().String()] = attribute
	}

	return attributesByName
}
