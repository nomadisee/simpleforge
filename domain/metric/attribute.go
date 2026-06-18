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
		return Attribute{}, localerr.Validation("attribute name cannot be empty", "use a name that is neither spaces nor \"\"")
	}

	if len(dto.Options) == 0 {
		return Attribute{}, localerr.Validation("attribute must have at least one option", "ensure your attribute has at least one option")
	}

	if localslice.HasDuplicate(localslice.Map(dto.Options, func(a AttributeOptionDto) string { return a.Name })) {
		return Attribute{}, localerr.Validation("attribute cannot contain duplicate options", "inspect your options for duplicate names")
	}

	if localslice.HasDuplicate(localslice.Map(dto.Options, func(a AttributeOptionDto) int { return a.Ordering })) {
		return Attribute{}, localerr.Validation("attribute cannot contain duplicate orderings", "use an ordering like 1, 2, 3, etc. that is unique for each option")
	}

	options := make([]AttributeOption, 0, len(dto.Options))
	for _, optionDto := range dto.Options {
		option, err := newAttributeOption(optionDto)
		if err != nil {
			return Attribute{}, err
		}

		options = append(options, option)
	}

	return Attribute{
		id:      AttributeId(uuid.New()),
		name:    generic.Name(dto.Name),
		options: options,
	}, nil
}

func (a *Attribute) GetOptionById(id AttributeOptionId) (AttributeOption, bool) {
	for _, option := range a.options {
		if option.Id() == id {
			return option, true
		}
	}
	return AttributeOption{}, false
}

func (a *Attribute) GetOptionByName(name generic.Name) (AttributeOption, bool) {
	for _, option := range a.options {
		if option.Name() == name {
			return option, true
		}
	}
	return AttributeOption{}, false
}

func (a *Attribute) Equals(other Attribute) bool {
	return a.id == other.id
}

func (a *Attribute) Id() AttributeId {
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

func (a *Attribute) Options() []AttributeOption {
	return slices.Clone(a.options)
}

func (a *Attribute) Dto() AttributeDto {
	return AttributeDto{
		Id:      a.id.UUID(),
		Name:    a.name.String(),
		Options: localslice.Map(a.options, func(a AttributeOption) AttributeOptionDto { return a.Dto() }),
	}
}

func ReconstituteAttribute(attributeDto AttributeDto) Attribute {
	return Attribute{
		id:      AttributeId(attributeDto.Id),
		name:    generic.Name(attributeDto.Name),
		options: localslice.Map(attributeDto.Options, ReconstituteAttributeOption),
	}
}
