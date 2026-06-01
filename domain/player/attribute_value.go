package player

import (
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"

	"github.com/google/uuid"
)

type AttributeValueAttributeDto struct {
	Id   uuid.UUID
	Name string
}

type AttributeValueAttribute struct {
	id   metric.AttributeId
	name generic.Name
}

func (a AttributeValueAttribute) Name() generic.Name {
	return a.name
}

type AttributeValueDto struct {
	Attribute AttributeValueAttributeDto
	OptionId  uuid.UUID
}

type NewAttributeValueDto struct {
	Attribute metric.Attribute
	OptionId  metric.AttributeOptionId
}

type AttributeValue struct {
	attribute AttributeValueAttribute
	optionId  metric.AttributeOptionId
}

func NewAttributeValue(dto NewAttributeValueDto) (AttributeValue, error) {
	if !dto.Attribute.Has(dto.OptionId) {
		return AttributeValue{}, localerr.Validation("selected option does not belong to this attribute")
	}

	return AttributeValue{
		attribute: AttributeValueAttribute{
			id:   dto.Attribute.Id(),
			name: dto.Attribute.Name(),
		},
		optionId: dto.OptionId,
	}, nil
}

func (a AttributeValue) Attribute() AttributeValueAttribute {
	return a.attribute
}

func (a AttributeValue) OptionId() metric.AttributeOptionId {
	return a.optionId
}

func ReconstituteAttributeValue(dto AttributeValueDto) AttributeValue {
	return AttributeValue{
		attribute: AttributeValueAttribute{
			id:   metric.AttributeId(dto.Attribute.Id),
			name: generic.Name(dto.Attribute.Name),
		},
		optionId: metric.AttributeOptionId(dto.OptionId),
	}
}
