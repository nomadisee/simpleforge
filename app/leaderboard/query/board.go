package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/leaderboard"
	"simpleforge/domain/ranking"
	"simpleforge/locallib/llog"
	"simpleforge/locallib/lslice"

	"github.com/google/uuid"
)

type BoardRepo interface {
	GetBoard(ctx context.Context, name generic.Name) (leaderboard.Board, error)
}

type GetBoardInput struct {
	Name string
}

type GetBoardOutput struct {
	Id         uuid.UUID
	Disabled   bool
	Name       string
	Columns    []GetBoardColumnOutput
	Formula    GetBoardFormulaOutput
	StartDate  string
	EndDate    *string
	LowestWins bool
}

type GetBoardColumnOutput struct {
	ColumnType string
	Name       string
	Label      string
	Aggregator *string
}

type GetBoardFormulaOutput struct {
	Root GetBoardExpressionOutput
}

type GetBoardExpressionOutput struct {
	Operator       *string
	Args           []GetBoardExpressionOutput
	Stat           *string
	StatAggregator *string
	Constant       *float64
}

type GetBoardQuery struct {
	boardRepo BoardRepo
}

func NewGetBoardQuery(boardRepo BoardRepo) GetBoardQuery {
	return GetBoardQuery{
		boardRepo: boardRepo,
	}
}

func (q GetBoardQuery) Execute(ctx context.Context, input GetBoardInput) (GetBoardOutput, error) {
	logger := llog.AppLogger(ctx, domain, "get_board")
	logger.Info("get board started")
	logger.Debug("input", llog.StructKey, input)

	board, err := q.boardRepo.GetBoard(ctx, generic.Name(input.Name))
	if err != nil {
		return GetBoardOutput{}, err
	}

	output := q.boardToGetBoardOutput(board)

	logger.Info(
		"get board completed",
		"board_id", output.Id,
		"board_name", output.Name,
		"result_count", len(output.Columns),
		llog.DurationMsKey, llog.RequestDurationMs(ctx),
	)
	logger.Debug("output", llog.StructKey, output)

	return output, nil
}

func (q GetBoardQuery) boardToGetBoardOutput(board leaderboard.Board) GetBoardOutput {
	var endDate *string
	endTime := board.TimeRange().EndTime()
	if endTime != nil {
		value := endTime.String()
		endDate = &value
	}

	return GetBoardOutput{
		Id:         board.Id().UUID(),
		Disabled:   board.Disabled(),
		Name:       board.Name().String(),
		Columns:    q.columnsToGetBoardColumnOutputs(board.Columns()),
		Formula:    q.formulaToGetBoardFormulaOutput(board.Formula()),
		StartDate:  board.TimeRange().StartTime().String(),
		EndDate:    endDate,
		LowestWins: board.LowestWins(),
	}
}

func (q GetBoardQuery) columnsToGetBoardColumnOutputs(columns []leaderboard.Column) []GetBoardColumnOutput {
	return lslice.Map(columns, q.columnToGetBoardColumnOutput)
}

func (q GetBoardQuery) columnToGetBoardColumnOutput(column leaderboard.Column) GetBoardColumnOutput {
	var aggregator *string

	if agg := column.Aggregator(); agg != nil {
		str := agg.String()
		aggregator = &str
	}

	return GetBoardColumnOutput{
		ColumnType: column.MetricType().String(),
		Name:       column.Name().String(),
		Label:      column.Label().String(),
		Aggregator: aggregator,
	}
}

func (q GetBoardQuery) formulaToGetBoardFormulaOutput(formula ranking.Formula) GetBoardFormulaOutput {
	return GetBoardFormulaOutput{
		Root: q.expressionToGetBoardExpressionOutput(formula.Root()),
	}
}

func (q GetBoardQuery) expressionToGetBoardExpressionOutput(expression ranking.Expression) GetBoardExpressionOutput {
	if expression.IsStat() {
		stat := expression.Stat().String()
		aggregator := expression.Aggregator().String()

		return GetBoardExpressionOutput{
			Stat:           &stat,
			StatAggregator: &aggregator,
		}
	}

	if expression.IsConstant() {
		constant := expression.Constant()
		return GetBoardExpressionOutput{
			Constant: &constant,
		}
	}

	operator := expression.Operator().String()
	return GetBoardExpressionOutput{
		Operator: &operator,
		Args: lslice.Map(expression.Args(), func(arg ranking.Expression) GetBoardExpressionOutput {
			return q.expressionToGetBoardExpressionOutput(arg)
		}),
	}
}
