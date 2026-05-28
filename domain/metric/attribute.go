package metric

import (
	"errors"
	"simpleforge/domain/generic"
	"strings"

	"github.com/google/uuid"
)

type AttributeDto struct {
	Id    uuid.UUID
	Name  string
	Group *AttributeGroupDto
}

type Attribute struct {
	id             AttributeId
	name           generic.Name
	attributeGroup *AttributeGroup
}

// private as it is owned by AttributeGroup which ensures data integrity
func newAttribute(dto AttributeDto, group *AttributeGroup) (Attribute, error) {
	if err := validateAttribute(dto); err != nil {
		return Attribute{}, err
	}

	return Attribute{id: AttributeId(uuid.New()), name: generic.Name(dto.Name), attributeGroup: group}, nil
}

func validateAttribute(dto AttributeDto) error {
	if strings.TrimSpace(dto.Name) == "" {
		return errors.New("attribute name cannot be empty")
	}

	return nil
}

func (a Attribute) Equals(other Attribute) bool {
	return a.name == other.name && a.attributeGroup.Equals(other.attributeGroup)
}

func (a Attribute) Id() AttributeId {
	return a.id
}

func (a Attribute) Group() *AttributeGroup {
	return a.attributeGroup
}

func (a Attribute) Name() generic.Name {
	return a.name
}

func (a Attribute) IsGTE(other Metric) bool {
	switch o := other.(type) {
	case Attribute:
		return a.attributeGroup.IsGTE(a, o)
	default:
		return false
	}
}

// private as it is owned by AttributeGroup which ensures data integrity
func (a Attribute) dto() AttributeDto {
	return AttributeDto{
		Id:   a.id.UUID(),
		Name: a.name.String(),
	}
}

func ReconstituteAttribute(dto AttributeDto, attributeGroup *AttributeGroup) Attribute {
	return Attribute{id: AttributeId(dto.Id), name: generic.Name(dto.Name), attributeGroup: attributeGroup}
}
