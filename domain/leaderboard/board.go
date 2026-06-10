package leaderboard

import (
	"simpleforge/domain/generic"
	"simpleforge/domain/ranking"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
	"simpleforge/locallib/localtime"
	"strings"
	"time"

	"github.com/google/uuid"
)

type NewBoardDto struct {
	Name       string
	Columns    []ColumnDto
	Formula    ranking.NewFormulaDto
	StartDate  time.Time
	EndDate    *time.Time
	LowestWins bool
}

type BoardDto struct {
	Id         uuid.UUID
	Name       string
	Columns    []ColumnDto
	Formula    ranking.FormulaDto
	StartDate  time.Time
	EndDate    *time.Time
	LowestWins bool
}

type Board struct {
	id             BoardID
	name           generic.Name
	columns        []Column
	rankingFormula ranking.Formula
	timeRange      localtime.TimeRange
	lowestWins     bool
}

func NewBoard(dto NewBoardDto) (Board, error) {
	trimmedBoardName := strings.TrimSpace(dto.Name)
	if trimmedBoardName == "" {
		return Board{}, localerr.Validation("leaderboard name cannot be empty")
	}

	columns := make([]Column, 0, len(dto.Columns))
	for _, columnDto := range dto.Columns {
		column, err := NewColumn(columnDto)
		if err != nil {
			return Board{}, err
		}
		columns = append(columns, column)
	}

	columns, err := NewColumns(dto.Columns)
	if err != nil {
		return Board{}, err
	}

	attributeColumns := localslice.Filter(columns, func(column Column) bool {
		return column.IsAttribute()
	})

	if len(attributeColumns) != len(localslice.Deduplicate(attributeColumns)) {
		return Board{}, localerr.Validation("leaderboard must have unique attribute columns")
	}

	statColumns := localslice.Filter(columns, func(column Column) bool {
		return column.IsStat()
	})

	if len(statColumns) != len(localslice.Deduplicate(statColumns)) {
		return Board{}, localerr.Validation("leaderboard must have unique stat columns")
	}

	dateRange, err := localtime.NewTimeRange(dto.StartDate, dto.EndDate)
	if err != nil {
		return Board{}, err
	}

	return Board{
		id:             BoardID(uuid.New()),
		name:           generic.Name(trimmedBoardName),
		columns:        columns,
		rankingFormula: ranking.NewFormula(dto.Formula),
		timeRange:      dateRange,
		lowestWins:     dto.LowestWins,
	}, nil
}

func (b Board) Id() BoardID {
	return b.id
}

func (b Board) Name() generic.Name {
	return b.name
}

func (b Board) Columns() []Column {
	return b.columns
}

func (b Board) Formula() ranking.Formula {
	return b.rankingFormula
}

func (b Board) TimeRange() localtime.TimeRange {
	return b.timeRange
}

func (b Board) LowestWins() bool {
	return b.lowestWins
}

func (b Board) Dto() BoardDto {
	return BoardDto{
		Id:         b.id.UUID(),
		Name:       b.name.String(),
		Columns:    localslice.Map(b.columns, func(column Column) ColumnDto { return column.Dto() }),
		Formula:    b.rankingFormula.Dto(),
		StartDate:  b.timeRange.StartTime(),
		EndDate:    b.timeRange.EndTime(),
		LowestWins: b.lowestWins,
	}
}

func ReconstituteBoard(dto BoardDto) Board {
	return Board{
		id:             BoardID(uuid.New()),
		name:           generic.Name(dto.Name),
		columns:        localslice.Map(dto.Columns, func(column ColumnDto) Column { return ReconstituteColumn(column) }),
		rankingFormula: ranking.ReconstituteFormula(dto.Formula),
		timeRange:      localtime.ReconstituteTimeRange(dto.StartDate, dto.EndDate),
		lowestWins:     dto.LowestWins,
	}
}
