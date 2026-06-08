package leaderboard

import (
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
)

type ColumnType string

const (
	AttributeColumn ColumnType = "attribute"
	StatColumn      ColumnType = "stat"
)

var (
	columnTypes = []ColumnType{AttributeColumn, StatColumn}
)

func NewColumnType(s string) (ColumnType, error) {
	columnType := ColumnType(s)
	if !localslice.Has(columnTypes, columnType) {
		return "", localerr.Validationf("column type %q is not supported", s)
	}

	return columnType, nil
}

func (c ColumnType) IsRankingAttribute() bool {
	return c == AttributeColumn
}

func (c ColumnType) IsRankingStat() bool {
	return c == StatColumn
}

func (c ColumnType) String() string {
	return string(c)
}
