package leaderboard

import (
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
)

func NewColumns(dtos []NewColumnDto) ([]Column, error) {
	columns := make([]Column, 0, len(dtos))
	attributeColumns := make([]Column, 0)
	statColumns := make([]Column, 0)

	for _, dto := range dtos {
		column, err := NewColumn(dto)
		if err != nil {
			return nil, err
		}

		columns = append(columns, column)

		if column.IsAttribute() {
			attributeColumns = append(attributeColumns, column)
		} else if column.IsStat() {
			statColumns = append(statColumns, column)
		}
	}

	labels := localslice.Map(columns, func(column Column) string {
		return column.Label().String()
	})

	if len(localslice.Deduplicate(labels)) != len(labels) {
		return nil, localerr.Validation("leaderboard must have unique labels", "inspect your columns for duplicate labels")
	}

	return columns, nil
}
