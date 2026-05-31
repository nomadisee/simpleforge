package player

import (
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"
)

type PlayerAttributeValueDto struct {
	Attributes metric.Attribute
	OptionId   *metric.AttributeOptionId
}

type PlayerAttributeValue struct {
	attribute metric.Attribute
	optionId  *metric.AttributeOptionId
}

func NewPlayerAttributeValue(dto PlayerAttributeValueDto) (PlayerAttributeValue, error) {
	if dto.OptionId != nil && !dto.Attributes.Has(*dto.OptionId) {
		return PlayerAttributeValue{}, localerr.Validation("selected option does not belong to this attribute")
	}

	return PlayerAttributeValue{
		attribute: dto.Attributes,
		optionId:  dto.OptionId,
	}, nil
}

func ReconstitutePlayerAttributeValue(dto PlayerAttributeValueDto) PlayerAttributeValue {
	return PlayerAttributeValue{
		attribute: dto.Attributes,
		optionId:  dto.OptionId,
	}
}
