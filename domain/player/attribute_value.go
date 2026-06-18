package player

import (
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"

	"github.com/google/uuid"
)

type AttributeValueDto struct {
	PlayerId  uuid.UUID
	Attribute metric.AttributeDto
	Option    metric.AttributeOptionDto
}

type NewAttributeValueDto struct {
	PlayerId  uuid.UUID
	Attribute metric.Attribute
	Option    metric.AttributeOption
}

type AttributeValue struct {
	playerId  PlayerId
	attribute metric.Attribute
	option    metric.AttributeOption
}

func NewAttributeValue(dto NewAttributeValueDto) (AttributeValue, error) {
	if !dto.Attribute.Has(dto.Option.Id()) {
		return AttributeValue{}, localerr.Validationf("selected option does not belong to attribute %q", "ensure option belongs to attribute", dto.Attribute.Name().String())
	}

	return AttributeValue{
		playerId:  PlayerId(dto.PlayerId),
		attribute: dto.Attribute,
		option:    dto.Option,
	}, nil
}

func (a AttributeValue) PlayerId() PlayerId {
	return a.playerId
}

func (a AttributeValue) Attribute() metric.Attribute {
	return a.attribute
}

func (a AttributeValue) Option() metric.AttributeOption {
	return a.option
}

func (a AttributeValue) Dto() AttributeValueDto {
	return AttributeValueDto{
		PlayerId:  a.playerId.UUID(),
		Attribute: a.attribute.Dto(),
		Option:    a.option.Dto(),
	}
}

func ReconstituteAttributeValue(dto AttributeValueDto) AttributeValue {
	return AttributeValue{
		playerId:  PlayerId(dto.PlayerId),
		attribute: metric.ReconstituteAttribute(dto.Attribute),
		option:    metric.ReconstituteAttributeOption(dto.Option),
	}
}
