package metric

import (
	"errors"
	"simpleforge/domain/generic"
	"simpleforge/locallib/localslice"
	"strings"

	"github.com/google/uuid"
)

type GroupDto struct {
	Id         uuid.UUID
	Name       string
	Attributes []AttributeDto
}

type Group struct {
	id         GroupId
	name       generic.Name
	attributes []Attribute
}

func NewGroup(name generic.Name, attributeNames []generic.Name) (Group, error) {
	if strings.TrimSpace(name.String()) == "" {
		return Group{}, errors.New("group name cannot be empty")
	}

	if len(attributeNames) == 0 {
		return Group{}, errors.New("group cannot be empty")
	}

	if localslice.HasDuplicate(attributeNames) {
		return Group{}, errors.New("group cannot contain duplicates")
	}

	group := Group{id: GroupId(uuid.New()), name: name}

	var attributes []Attribute
	for _, attributeName := range attributeNames {
		attribute, err := newAttribute(attributeName, &group)
		if err != nil {
			return Group{}, err
		}

		attributes = append(attributes, attribute)
	}

	group.attributes = attributes

	return group, nil
}

func (g *Group) AddAttribute(attribute Attribute) {
	appended := append(g.attributes, attribute)
	if !localslice.HasDuplicate(appended) {
		g.attributes = appended
	}
}

func (g *Group) Id() GroupId {
	return g.id
}

func (g *Group) SetId(uuid uuid.UUID) GroupId {
	g.id = GroupId(uuid)
	return g.id
}

func (g *Group) Name() generic.Name {
	return g.name
}

func (g *Group) Has(value Attribute) bool {
	return localslice.Has(g.attributes, value)
}

func (g *Group) HasByName(name generic.Name) bool {
	return localslice.Has(localslice.Map(g.attributes, func(a Attribute) generic.Name { return a.Name() }), name)
}

func (g *Group) Attributes() []Attribute {
	return g.attributes
}

func (g *Group) GetAttributeByName(name generic.Name) (Attribute, bool) {
	for _, attribute := range g.attributes {
		if attribute.Name() == name {
			return attribute, true
		}
	}
	return Attribute{}, false
}

func (g *Group) Equals(other *Group) bool {
	if g == nil || other == nil {
		return false
	}
	return g.id == other.id
}

func (g *Group) GetOrDefault(a Attribute, defaultVid Attribute) Attribute {
	for _, attribute := range g.attributes {
		if attribute.id == a.id {
			return attribute
		}
	}

	return defaultVid
}

func (g *Group) IsGTE(a, b Attribute) bool {
	if !g.Equals(a.group) || !g.Equals(b.group) {
		return false
	}

	for _, attribute := range g.attributes {
		if attribute.id == a.id {
			return true
		}

		if attribute.id == b.id {
			return false
		}
	}

	return false
}

func (g *Group) Dto() GroupDto {
	dto := GroupDto{
		Id:         g.id.UUID(),
		Name:       g.name.String(),
		Attributes: localslice.Map(g.attributes, func(a Attribute) AttributeDto { return a.dto() }),
	}

	for _, attribute := range dto.Attributes {
		attribute.Group = &dto
	}

	return dto
}

func ReconstituteGroup(id GroupId, name generic.Name, attributes []Attribute) *Group {
	return &Group{id: id, name: name, attributes: attributes}
}
