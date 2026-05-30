package metric

import (
	"errors"
	"simpleforge/domain/generic"
	"simpleforge/locallib/localslice"
	"strings"

	"github.com/google/uuid"
)

type AttributeGroupDto struct {
	Id         uuid.UUID
	Name       string
	Attributes []AttributeDto
}

type AttributeGroup struct {
	id         GroupId
	name       generic.Name
	attributes []Attribute
}

func NewGroup(dto AttributeGroupDto) (AttributeGroup, error) {
	if strings.TrimSpace(dto.Name) == "" {
		return AttributeGroup{}, errors.New("group name cannot be empty")
	}

	group := AttributeGroup{id: GroupId(uuid.New()), name: generic.Name(dto.Name)}
	err := group.NewAttributes(dto.Attributes)
	if err != nil {
		return AttributeGroup{}, err
	}

	return group, nil
}

func (g *AttributeGroup) NewAttributes(attributeDtos []AttributeDto) error {
	if len(attributeDtos) == 0 {
		return errors.New("group cannot be empty")
	}

	if localslice.HasDuplicate(localslice.Map(attributeDtos, func(a AttributeDto) string { return a.Name })) {
		return errors.New("group cannot contain duplicates")
	}

	g.attributes = []Attribute{}
	for _, attributeName := range attributeDtos {
		attribute, err := newAttribute(attributeName, g)
		if err != nil {
			return err
		}

		g.attributes = append(g.attributes, attribute)
	}

	return nil
}

func (g *AttributeGroup) SetAttributes(attributes []Attribute) error {
	if len(attributes) == 0 {
		return errors.New("group cannot be empty")
	}

	if localslice.HasDuplicate(localslice.Map(attributes, func(a Attribute) string { return a.Name().String() })) {
		return errors.New("group cannot contain duplicates")
	}

	g.attributes = attributes

	return nil
}

func (g *AttributeGroup) AddAttribute(attribute Attribute) {
	appended := append(g.attributes, attribute)
	if !localslice.HasDuplicate(appended) {
		g.attributes = appended
	}
}

func (g *AttributeGroup) Id() GroupId {
	return g.id
}

func (g *AttributeGroup) SetId(uuid uuid.UUID) GroupId {
	g.id = GroupId(uuid)
	return g.id
}

func (g *AttributeGroup) Name() generic.Name {
	return g.name
}

func (g *AttributeGroup) Has(value Attribute) bool {
	return localslice.Has(g.attributes, value)
}

func (g *AttributeGroup) HasByName(name generic.Name) bool {
	return localslice.Has(localslice.Map(g.attributes, func(a Attribute) generic.Name { return a.Name() }), name)
}

func (g *AttributeGroup) Attributes() []Attribute {
	return g.attributes
}

func (g *AttributeGroup) AttributeDtos() []AttributeDto {
	return localslice.Map(g.attributes, func(a Attribute) AttributeDto { return a.dto() })
}

func (g *AttributeGroup) GetAttributeByName(name generic.Name) (Attribute, bool) {
	for _, attribute := range g.attributes {
		if attribute.Name() == name {
			return attribute, true
		}
	}
	return Attribute{}, false
}

func (g *AttributeGroup) Equals(other *AttributeGroup) bool {
	if g == nil || other == nil {
		return false
	}
	return g.id == other.id
}

func (g *AttributeGroup) GetOrDefault(a Attribute, defaultVid Attribute) Attribute {
	for _, attribute := range g.attributes {
		if attribute.id == a.id {
			return attribute
		}
	}

	return defaultVid
}

func (g *AttributeGroup) IsGTE(a, b Attribute) bool {
	if !g.Equals(a.attributeGroup) || !g.Equals(b.attributeGroup) {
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

func (g *AttributeGroup) Dto() AttributeGroupDto {
	dto := AttributeGroupDto{
		Id:         g.id.UUID(),
		Name:       g.name.String(),
		Attributes: localslice.Map(g.attributes, func(a Attribute) AttributeDto { return a.dto() }),
	}

	for _, attribute := range dto.Attributes {
		attribute.Group = &dto
	}

	return dto
}

func ReconstituteAttributeGroup(attributeGroupDto AttributeGroupDto) AttributeGroup {
	group := AttributeGroup{
		id:   GroupId(attributeGroupDto.Id),
		name: generic.Name(attributeGroupDto.Name),
	}

	attributes := localslice.Map(attributeGroupDto.Attributes, func(dto AttributeDto) Attribute {
		return ReconstituteAttribute(dto, &group)
	})

	group.attributes = attributes

	return group
}
