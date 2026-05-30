package player

import (
	"errors"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
)

type PlayerAttributeValueDto struct {
	AttributeGroup metric.Attribute
	Attribute      metric.AttributeOption
	Value          string
}

type PlayerAttributeValue struct {
	attributeGroup metric.Attribute
	attribute      metric.AttributeOption
	value          generic.Name
}

func NewPlayerAttributeValue(dto PlayerAttributeValueDto) (PlayerAttributeValue, error) {
	if !dto.AttributeGroup.Has(dto.Attribute) {
		return PlayerAttributeValue{}, errors.New("attribute group does not contain attribute")
	}

	return PlayerAttributeValue{
		attributeGroup: dto.AttributeGroup,
		attribute:      dto.Attribute,
		value:          generic.Name(dto.Value),
	}, nil
}
