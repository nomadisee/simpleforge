package leaderboard

import (
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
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

func NewBoard(
	dto NewBoardDto,
	statsByName map[string]metric.Stat,
	attributesByName map[string]metric.Attribute,
) (Board, error) {
	trimmedBoardName := strings.TrimSpace(dto.Name)
	if trimmedBoardName == "" {
		return Board{}, localerr.Validation("leaderboard name cannot be empty")
	}

	columns, err := NewColumns(dto.Columns)
	if err != nil {
		return Board{}, err
	}

	if err := validateColumnReferences(columns, statsByName, attributesByName); err != nil {
		return Board{}, err
	}

	formula, err := ranking.NewFormula(dto.Formula, statsByName)
	if err != nil {
		return Board{}, err
	}

	dateRange, err := localtime.NewTimeRange(dto.StartDate, dto.EndDate)
	if err != nil {
		return Board{}, err
	}

	return Board{
		id:             BoardID(uuid.New()),
		name:           generic.Name(trimmedBoardName),
		columns:        columns,
		rankingFormula: formula,
		timeRange:      dateRange,
		lowestWins:     dto.LowestWins,
	}, nil
}

func validateColumnReferences(
	columns []Column,
	statsByName map[string]metric.Stat,
	attributesByName map[string]metric.Attribute,
) error {
	for _, column := range columns {
		name := column.Name().String()

		if column.IsStat() {
			if _, ok := statsByName[name]; !ok {
				return localerr.Validationf("stat column %q does not exist", name)
			}
			continue
		}

		if column.IsAttribute() {
			if _, ok := attributesByName[name]; !ok {
				return localerr.Validationf("attribute column %q does not exist", name)
			}
			continue
		}

		return localerr.Validationf("unknown column type for %q", column.MetricType().String())
	}

	return nil
}

func (b *Board) SetId(id BoardID) {
	b.id = id
}

func (b *Board) Id() BoardID {
	return b.id
}

func (b *Board) Name() generic.Name {
	return b.name
}

func (b *Board) Columns() []Column {
	return b.columns
}

func (b *Board) Formula() ranking.Formula {
	return b.rankingFormula
}

func (b *Board) StatNames() []string {
	return b.rankingFormula.StatNames()
}

func (b *Board) TimeRange() localtime.TimeRange {
	return b.timeRange
}

func (b *Board) LowestWins() bool {
	return b.lowestWins
}

func (b *Board) Dto() BoardDto {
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
		id:             BoardID(dto.Id),
		name:           generic.Name(dto.Name),
		columns:        localslice.Map(dto.Columns, func(column ColumnDto) Column { return ReconstituteColumn(column) }),
		rankingFormula: ranking.ReconstituteFormula(dto.Formula),
		timeRange:      localtime.ReconstituteTimeRange(dto.StartDate, dto.EndDate),
		lowestWins:     dto.LowestWins,
	}
}
