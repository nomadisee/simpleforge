package player

import (
	"errors"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"
	"strings"

	"github.com/google/uuid"
)

type PlayerDto struct {
	Id               uuid.UUID
	Name             string
	AttributesGroups []metric.AttributeDto
}

type Player struct {
	id               PlayerID
	name             generic.Name
	attributesGroups []metric.Attribute
}

func NewPlayer(dto PlayerDto) (Player, error) {
	if len(strings.TrimSpace(dto.Name)) == 0 {
		return Player{}, errors.New("player name cannot be empty")
	}

	if localslice.HasDuplicate(
		localslice.Map(
			dto.AttributesGroups,
			func(ag metric.AttributeDto) uuid.UUID {
				return ag.Id
			},
		),
	) {
		return Player{}, errors.New("player cannot have duplicate attribute groups")
	}

	return Player{
		id:               PlayerID(uuid.New()),
		name:             generic.Name(dto.Name),
		attributesGroups: localslice.Map(dto.AttributesGroups, metric.ReconstituteAttributeGroup),
	}, nil
}

func (p Player) GetAttributeGroups() []metric.Attribute {
	return p.attributesGroups
}

func ReconstitutePlayer(dto PlayerDto) Player {
	attributeGroups := localslice.Map(dto.AttributesGroups, metric.ReconstituteAttributeGroup)
	return Player{
		id:               PlayerID(dto.Id),
		attributesGroups: attributeGroups,
	}
}
