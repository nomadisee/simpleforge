package player

import (
	"errors"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
)

type PlayerAttributeValueDto struct {
	Attributes metric.Attribute
	Option     metric.AttributeOption
	Value      string
}

type PlayerAttributeValue struct {
	attribute metric.Attribute
	option    metric.AttributeOption
	value     generic.Name
}

func NewPlayerAttributeValue(dto PlayerAttributeValueDto) (PlayerAttributeValue, error) {
	if !dto.Attributes.Has(dto.Option) {
		return PlayerAttributeValue{}, errors.New("attribute does not contain option")
	}

	return PlayerAttributeValue{
		attribute: dto.Attributes,
		option:    dto.Option,
		value:     generic.Name(dto.Value),
	}, nil
}
