package player

import (
	"errors"
	"simpleforge/domain/metric"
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
		return PlayerAttributeValue{}, errors.New("attribute does not contain option")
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
