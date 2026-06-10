package leaderboard

import "simpleforge/domain/generic"

type ColumnDto struct {
	ColumnType string
	Name       string
}

type Column struct {
	columnType ColumnType
	name       generic.Name
}

func NewColumn(dto ColumnDto) (Column, error) {
	columnType, err := NewColumnType(dto.ColumnType)
	if err != nil {
		return Column{}, err
	}

	return Column{
		columnType: columnType,
		name:       generic.Name(dto.Name),
	}, nil
}

func (c Column) ColumnType() ColumnType {
	return c.columnType
}

func (c Column) Name() generic.Name {
	return c.name
}

func (c Column) IsAttribute() bool {
	return c.columnType.IsAttribute()
}

func (c Column) IsStat() bool {
	return c.columnType.IsStat()
}

func (c Column) Dto() ColumnDto {
	return ColumnDto{
		ColumnType: c.columnType.String(),
		Name:       c.name.String(),
	}
}

func ReconstituteColumn(dto ColumnDto) Column {
	return Column{
		columnType: ColumnType(dto.ColumnType),
		name:       generic.Name(dto.Name),
	}
}
