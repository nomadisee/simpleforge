package metric

import (
	"simpleforge/domain/generic"
	"simpleforge/locallib/localerr"
	"strings"

	"github.com/google/uuid"
)

type AttributeOptionDto struct {
	Id        uuid.UUID
	Name      string
	Ordering  int
	IsDefault bool
}

type AttributeOption struct {
	id        AttributeOptionId
	name      generic.Name
	ordering  int
	isDefault bool
}

// private as it is owned by Attribute which ensures data integrity
func newAttributeOption(dto AttributeOptionDto) (AttributeOption, error) {
	if strings.TrimSpace(dto.Name) == "" {
		return AttributeOption{}, localerr.Validation("attribute option name cannot be empty")
	}

	if dto.Ordering < 1 {
		return AttributeOption{}, localerr.Validation("attribute ordering must be greater than 0")
	}

	return AttributeOption{
		id:        AttributeOptionId(uuid.New()),
		name:      generic.Name(dto.Name),
		ordering:  dto.Ordering,
		isDefault: dto.IsDefault,
	}, nil
}

func (a AttributeOption) Id() AttributeOptionId {
	return a.id
}

func (a AttributeOption) Name() generic.Name {
	return a.name
}

func (a AttributeOption) Ordering() int {
	return a.ordering
}

func (a AttributeOption) IsDefault() bool {
	return a.isDefault
}

// private as it is owned by Attribute which ensures data integrity
func (a AttributeOption) dto() AttributeOptionDto {
	return AttributeOptionDto{
		Id:        a.id.UUID(),
		Name:      a.name.String(),
		Ordering:  a.ordering,
		IsDefault: a.isDefault,
	}
}

func ReconstituteAttributeOption(dto AttributeOptionDto) AttributeOption {
	return AttributeOption{
		id:        AttributeOptionId(dto.Id),
		name:      generic.Name(dto.Name),
		ordering:  dto.Ordering,
		isDefault: dto.IsDefault,
	}
}
