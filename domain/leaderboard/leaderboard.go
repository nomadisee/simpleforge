package leaderboard

import (
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/domain/ranking"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
	"simpleforge/locallib/localtime"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

type BoardID uuid.UUID

type BoardDto struct {
	Id                uuid.UUID
	Name              string
	Columns           []ColumnDto
	Formula           ranking.NewFormulaDto
	RankingAttributes []metric.Attribute
	StartDate         *time.Time
	EndDate           *time.Time
	RankingOrder      *ranking.Order
}

type Board struct {
	id                BoardID
	name              generic.Name
	columns           []Column
	rankingFormula    ranking.Formula
	rankingAttributes []metric.Attribute
	timeRange         localtime.TimeRange
	rankingOrder      ranking.Order
}

func NewBoard(dto BoardDto) (Board, error) {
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

	attributeColumns := localslice.Filter(columns, func(column Column) bool {
		return column.IsRankingAttribute()
	})

	if len(attributeColumns) != len(localslice.RemoveDuplicates(attributeColumns)) {
		return Board{}, localerr.Validation("leaderboard must have unique attribute columns")
	}

	statColumns := localslice.Filter(columns, func(column Column) bool {
		return column.IsRankingStat()
	})

	if len(statColumns) != len(localslice.RemoveDuplicates(statColumns)) {
		return Board{}, localerr.Validation("leaderboard must have unique stat columns")
	}

	var startDate time.Time
	if dto.StartDate != nil {
		startDate = *dto.StartDate
	}

	dateRange, err := localtime.NewTimeRange(startDate, dto.EndDate)
	if err != nil {
		return Board{}, err
	}

	rankingOrder := ranking.HighestWins
	if dto.RankingOrder != nil {
		rankingOrder = *dto.RankingOrder
	}

	return Board{
		id:                BoardID(uuid.New()),
		name:              generic.Name(trimmedBoardName),
		columns:           columns,
		rankingFormula:    ranking.NewFormula(dto.Formula),
		rankingAttributes: slices.Clone(dto.RankingAttributes),
		timeRange:         dateRange,
		rankingOrder:      rankingOrder,
	}, nil
}
