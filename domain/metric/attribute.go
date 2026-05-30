package metric

import (
	"errors"
	"simpleforge/domain/generic"
	"simpleforge/locallib/localslice"
	"strings"

	"github.com/google/uuid"
)

type AttributeDto struct {
	Id                uuid.UUID
	Name              string
	Options           []AttributeOptionDto
	DefaultOptionName string
}

type Attribute struct {
	id              AttributeId
	name            generic.Name
	options         []AttributeOption
	defaultOptionId AttributeOptionId
}

func NewAttribute(dto AttributeDto) (Attribute, error) {
	if strings.TrimSpace(dto.Name) == "" {
		return Attribute{}, errors.New("option name cannot be empty")
	}

	if len(dto.Options) == 0 {
		return Attribute{}, errors.New("option must have options")
	}

	if localslice.HasDuplicate(localslice.Map(dto.Options, func(a AttributeOptionDto) string { return a.Name })) {
		return Attribute{}, errors.New("option group cannot contain duplicates")
	}

	options := make([]AttributeOption, 0, len(dto.Options))
	isDefaultCount := 0
	for _, optionDto := range dto.Options {
		if optionDto.IsDefault {
			isDefaultCount++
		}
		option, err := newAttributeOption(optionDto)
		if err != nil {
			return Attribute{}, err
		}

		options = append(options, option)
	}
	if isDefaultCount != 1 {
		return Attribute{}, errors.New("attribute must have exactly one default option")
	}

	var defaultAttributeId AttributeOptionId
	for _, option := range options {
		if option.Name().String() == dto.DefaultOptionName {
			defaultAttributeId = option.Id()
			break
		}
	}
	if defaultAttributeId.IsEmpty() {
		return Attribute{}, errors.New("default option not found")
	}

	return Attribute{
		id:              AttributeId(uuid.New()),
		name:            generic.Name(dto.Name),
		options:         options,
		defaultOptionId: defaultAttributeId,
	}, nil
}

func (a *Attribute) DefaultOption() AttributeOption {
	for _, attribute := range a.options {
		if attribute.Id() == a.defaultOptionId {
			return attribute
		}
	}

	return AttributeOption{}
}

func (a *Attribute) SetAttributes(attributes []AttributeOption) error {
	if len(attributes) == 0 {
		return errors.New("attribute group cannot be empty")
	}

	if localslice.HasDuplicate(localslice.Map(attributes, func(a AttributeOption) string { return a.Name().String() })) {
		return errors.New("attribute group cannot contain duplicates")
	}

	a.options = attributes

	return nil
}

func (a *Attribute) AddAttribute(attribute AttributeOption) {
	appended := append(a.options, attribute)
	if !localslice.HasDuplicate(appended) {
		a.options = appended
	}
}

func (a *Attribute) Id() AttributeId {
	return a.id
}

func (a *Attribute) SetId(uuid uuid.UUID) AttributeId {
	a.id = AttributeId(uuid)
	return a.id
}

func (a *Attribute) Name() generic.Name {
	return a.name
}

func (a *Attribute) Has(attribute AttributeOption) bool {
	return localslice.Has(a.options, attribute)
}

func (a *Attribute) HasByName(name generic.Name) bool {
	return localslice.Has(localslice.Map(a.options, func(a AttributeOption) generic.Name { return a.Name() }), name)
}

func (a *Attribute) Options() []AttributeOption {
	return a.options
}

func (a *Attribute) AttributeDtos() []AttributeOptionDto {
	return localslice.Map(a.options, func(a AttributeOption) AttributeOptionDto { return a.dto() })
}

func (a *Attribute) GetAttributeById(metricId AttributeOptionId) (AttributeOption, bool) {
	for _, attribute := range a.options {
		if attribute.Id() == metricId {
			return attribute, true
		}
	}
	return AttributeOption{}, false
}

func (a *Attribute) GetAttributeByName(name generic.Name) (AttributeOption, bool) {
	for _, attribute := range a.options {
		if attribute.Name() == name {
			return attribute, true
		}
	}
	return AttributeOption{}, false
}

func (a *Attribute) Equals(other *Attribute) bool {
	if a == nil || other == nil {
		return false
	}
	return a.id == other.id
}

func (a *Attribute) Dto() AttributeDto {
	return AttributeDto{
		Id:                a.id.UUID(),
		Name:              a.name.String(),
		Options:           localslice.Map(a.options, func(a AttributeOption) AttributeOptionDto { return a.dto() }),
		DefaultOptionName: a.DefaultOption().Name().String(),
	}
}

func ReconstituteAttributeGroup(attributeGroupDto AttributeDto) Attribute {
	return Attribute{
		id:      AttributeId(attributeGroupDto.Id),
		name:    generic.Name(attributeGroupDto.Name),
		options: localslice.Map(attributeGroupDto.Options, ReconstituteAttributeOption),
	}
}
