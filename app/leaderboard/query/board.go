package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/leaderboard"
	"simpleforge/domain/ranking"
	"simpleforge/locallib/localslice"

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
}

type GetBoardFormulaOutput struct {
	Terms []GetBoardTermOutput
}

type GetBoardTermOutput struct {
	Factors []GetBoardFactorOutput
}

type GetBoardFactorOutput struct {
	Coefficient float64
	Stat        string
	Exponent    float64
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
	board, err := q.boardRepo.GetBoard(ctx, generic.Name(input.Name))
	if err != nil {
		return GetBoardOutput{}, err
	}

	return q.boardToGetBoardOutput(board), nil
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
		Name:       board.Name().String(),
		Columns:    q.columnsToGetBoardColumnOutputs(board.Columns()),
		Formula:    q.formulaToGetBoardFormulaOutput(board.Formula()),
		StartDate:  board.TimeRange().StartTime().String(),
		EndDate:    endDate,
		LowestWins: board.LowestWins(),
	}
}

func (q GetBoardQuery) columnsToGetBoardColumnOutputs(columns []leaderboard.Column) []GetBoardColumnOutput {
	return localslice.Map(columns, q.columnToGetBoardColumnOutput)
}

func (q GetBoardQuery) columnToGetBoardColumnOutput(column leaderboard.Column) GetBoardColumnOutput {
	return GetBoardColumnOutput{
		ColumnType: column.ColumnType().String(),
		Name:       column.Name().String(),
	}
}

func (q GetBoardQuery) formulaToGetBoardFormulaOutput(formula ranking.Formula) GetBoardFormulaOutput {
	return GetBoardFormulaOutput{
		Terms: localslice.Map(formula.Terms(), q.termToGetBoardTermOutput),
	}
}

func (q GetBoardQuery) termToGetBoardTermOutput(term ranking.Term) GetBoardTermOutput {
	return GetBoardTermOutput{
		Factors: localslice.Map(term.Factors(), q.factorToGetBoardFactorOutput),
	}
}

func (q GetBoardQuery) factorToGetBoardFactorOutput(factor ranking.Factor) GetBoardFactorOutput {
	return GetBoardFactorOutput{
		Coefficient: factor.Coefficient(),
		Stat:        factor.Stat().String(),
		Exponent:    factor.Exponent(),
	}
}
