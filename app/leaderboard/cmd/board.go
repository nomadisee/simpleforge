package cmd

import (
	"context"
	"simpleforge/domain/leaderboard"
	"simpleforge/domain/metric"
	"simpleforge/domain/ranking"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/locallog"
	"simpleforge/locallib/localslice"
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
	UpsertBoard(ctx context.Context, board leaderboard.Board) (leaderboard.Board, error)
}

type CreateBoardExpressionInput struct {
	Operator       *string
	Args           []CreateBoardExpressionInput
	Stat           *string
	StatAggregator *string
	Constant       *float64
}

type CreateBoardFormulaInput struct {
	Root CreateBoardExpressionInput
}

// Backwards-compatible alias for the old typo'd type name while callers are updated.
type CreateCreateBoardFormulaInput = CreateBoardFormulaInput

type CreateBoardColumnInput struct {
	Type       string
	Name       string
	Label      *string
	Aggregator *string
}

type CreateBoardInput struct {
	Name       string
	Columns    []CreateBoardColumnInput
	Formula    CreateBoardFormulaInput
	StartDate  time.Time
	EndDate    *time.Time
	LowestWins bool
}

type CreateBoardExpressionOutput struct {
	Operator       *string
	Args           []CreateBoardExpressionOutput
	Stat           *string
	StatAggregator *string
	Constant       *float64
}

type CreateBoardFormulaOutput struct {
	Root CreateBoardExpressionOutput
}

type CreateBoardColumnOutput struct {
	Type       string
	Name       string
	Label      string
	Aggregator *string
}

type CreateBoardOutput struct {
	Id         uuid.UUID
	Name       string
	Columns    []CreateBoardColumnOutput
	Formula    CreateBoardFormulaOutput
	StartDate  time.Time
	EndDate    *time.Time
	LowestWins bool
}

type CreateBoardCmd struct {
	statsRepo      StatsRepo
	attributesRepo AttributesRepo
	boardRepo      BoardRepo
}

func NewUpsertBoardCmd(statsRepo StatsRepo, attributesRepo AttributesRepo, boardRepo BoardRepo) CreateBoardCmd {
	return CreateBoardCmd{
		statsRepo:      statsRepo,
		attributesRepo: attributesRepo,
		boardRepo:      boardRepo,
	}
}

func (c CreateBoardCmd) Execute(ctx context.Context, input CreateBoardInput) (CreateBoardOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "upsert_board")
	logger.Info("upsert board started")
	logger.Debug("input", locallog.StructKey, input)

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
				Columns: localslice.Map(input.Columns, func(c CreateBoardColumnInput) leaderboard.NewColumnDto {
					return leaderboard.NewColumnDto{
						Metric: metric.MetricDto{
							MetricType: c.Type,
							Name:       c.Name,
						},
						Label:      c.Label,
						Aggregator: c.Aggregator,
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

		board, err = c.boardRepo.UpsertBoard(ctx, board)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return CreateBoardOutput{}, err
	}

	boardDto := board.Dto()

	output := CreateBoardOutput{
		Id:   board.Id().UUID(),
		Name: board.Name().String(),
		Columns: localslice.Map(
			board.Columns(), func(column leaderboard.Column) CreateBoardColumnOutput {
				var aggregator string

				if agg := column.Aggregator(); agg != nil {
					aggregator = agg.String()
				}

				return CreateBoardColumnOutput{
					Type:       column.MetricType().String(),
					Name:       column.Name().String(),
					Label:      column.Label().String(),
					Aggregator: &aggregator,
				}
			},
		),
		Formula:    createBoardFormulaOutputFromDto(boardDto.Formula),
		StartDate:  board.TimeRange().StartTime(),
		EndDate:    board.TimeRange().EndTime(),
		LowestWins: boardDto.LowestWins,
	}

	logger.Info(
		"upsert board completed",
		"board_id", output.Id,
		"board_name", output.Name,
		"result_count", len(output.Columns),
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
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
		Stat:           i.Stat,
		StatAggregator: i.StatAggregator,
		Constant:       i.Constant,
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
		Stat:           dto.Stat,
		StatAggregator: dto.StatAggregator,
		Constant:       dto.Constant,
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
