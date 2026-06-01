package metric

import (
	"simpleforge/domain/generic"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
	"slices"
	"strings"

	"github.com/google/uuid"
)

type AttributeDto struct {
	Id      uuid.UUID
	Name    string
	Options []AttributeOptionDto
}

type Attribute struct {
	id      AttributeId
	name    generic.Name
	options []AttributeOption
}

func NewAttribute(dto AttributeDto) (Attribute, error) {
	if strings.TrimSpace(dto.Name) == "" {
		return Attribute{}, localerr.Validation("attribute name cannot be empty")
	}

	if len(dto.Options) == 0 {
		return Attribute{}, localerr.Validation("attribute must have at least one option")
	}

	if localslice.HasDuplicate(localslice.Map(dto.Options, func(a AttributeOptionDto) string { return a.Name })) {
		return Attribute{}, localerr.Validation("attribute cannot contain duplicate options")
	}

	if localslice.HasDuplicate(localslice.Map(dto.Options, func(a AttributeOptionDto) int { return a.Ordering })) {
		return Attribute{}, localerr.Validation("attribute cannot contain duplicate orderings")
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
		return Attribute{}, localerr.Validation("attribute must have exactly one default option")
	}

	return Attribute{
		id:      AttributeId(uuid.New()),
		name:    generic.Name(dto.Name),
		options: options,
	}, nil
}

func (a *Attribute) SetOptions(options []AttributeOption) error {
	if len(options) == 0 {
		return localerr.Validation("attribute must have at least one option")
	}

	if localslice.HasDuplicate(localslice.Map(options, func(a AttributeOption) string { return a.Name().String() })) {
		return localerr.Validation("attribute cannot contain duplicate options")
	}

	a.options = options

	return nil
}

func (a *Attribute) AddOption(option AttributeOption) {
	appended := append(a.options, option)
	if !localslice.HasDuplicate(appended) {
		a.options = appended
	}
}

func (a *Attribute) GetOptionById(id AttributeOptionId) (AttributeOption, bool) {
	for _, option := range a.options {
		if option.Id() == id {
			return option, true
		}
	}
	return AttributeOption{}, false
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

func (a *Attribute) Has(id AttributeOptionId) bool {
	for _, option := range a.options {
		if option.Id() == id {
			return true
		}
	}
	return false
}

func (a *Attribute) HasByName(name generic.Name) bool {
	return localslice.Has(localslice.Map(a.options, func(a AttributeOption) generic.Name { return a.Name() }), name)
}

func (a *Attribute) Options() []AttributeOption {
	return slices.Clone(a.options)
}

func (a *Attribute) OptionDtos() []AttributeOptionDto {
	return localslice.Map(a.options, func(a AttributeOption) AttributeOptionDto { return a.dto() })
}

func (a *Attribute) Equals(other *Attribute) bool {
	if a == nil || other == nil {
		return false
	}
	return a.id == other.id
}

func (a *Attribute) Dto() AttributeDto {
	return AttributeDto{
		Id:      a.id.UUID(),
		Name:    a.name.String(),
		Options: localslice.Map(a.options, func(a AttributeOption) AttributeOptionDto { return a.dto() }),
	}
}

func ReconstituteAttribute(attributeDto AttributeDto) Attribute {
	return Attribute{
		id:      AttributeId(attributeDto.Id),
		name:    generic.Name(attributeDto.Name),
		options: localslice.Map(attributeDto.Options, ReconstituteAttributeOption),
	}
}
