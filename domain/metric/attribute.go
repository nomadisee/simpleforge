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
	Group *GroupDto
}

type Attribute struct {
	id    AttributeId
	name  generic.Name
	group *Group
}

// private as it is owned by Group which ensures data integrity
func newAttribute(name generic.Name, group *Group) (Attribute, error) {
	if strings.TrimSpace(name.String()) == "" {
		return Attribute{}, errors.New("attribute name cannot be empty")
	}

	return Attribute{id: AttributeId(uuid.New()), name: name, group: group}, nil
}

func (a Attribute) Equals(other Attribute) bool {
	return a.name == other.name && a.group.Equals(other.group)
}

func (a Attribute) Id() AttributeId {
	return a.id
}

func (a Attribute) Group() *Group {
	return a.group
}

func (a Attribute) Name() generic.Name {
	return a.name
}

func (a Attribute) IsGTE(other Metric) bool {
	switch o := other.(type) {
	case Attribute:
		return a.group.IsGTE(a, o)
	default:
		return false
	}
}

// private as it is owned by Group which ensures data integrity
func (a Attribute) dto() AttributeDto {
	return AttributeDto{
		Id:   a.id.UUID(),
		Name: a.name.String(),
	}
}

func ReconstituteAttribute(id AttributeId, name generic.Name, group *Group) Attribute {
	return Attribute{id: id, name: name, group: group}
}
