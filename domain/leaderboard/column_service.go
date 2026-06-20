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

	if len(localslice.Deduplicate(attributeColumns)) != len(attributeColumns) {
		return nil, localerr.Validation("leaderboard must have unique attribute columns", "inspect your columns for duplicate attribute names")
	}

	if len(localslice.Deduplicate(statColumns)) != len(statColumns) {
		return nil, localerr.Validation("leaderboard must have unique stat columns", "inspect your columns for duplicate stat names")
	}

	return columns, nil
}
