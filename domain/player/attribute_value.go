package player

import (
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"
)

type AttributeValueDto struct {
	Attributes metric.Attribute
	OptionId   *metric.AttributeOptionId
}

type AttributeValue struct {
	attribute metric.Attribute
	optionId  *metric.AttributeOptionId
}

func NewAttributeValue(dto AttributeValueDto) (AttributeValue, error) {
	if dto.OptionId != nil && !dto.Attributes.Has(*dto.OptionId) {
		return AttributeValue{}, localerr.Validation("selected option does not belong to this attribute")
	}

	return AttributeValue{
		attribute: dto.Attributes,
		optionId:  dto.OptionId,
	}, nil
}

func ReconstituteAttributeValue(dto AttributeValueDto) AttributeValue {
	return AttributeValue{
		attribute: dto.Attributes,
		optionId:  dto.OptionId,
	}
}
