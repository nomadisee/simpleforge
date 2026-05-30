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
	Id         uuid.UUID
	Name       string
	Attributes []metric.AttributeDto
}

type Player struct {
	id         PlayerID
	name       generic.Name
	attributes []metric.Attribute
}

func NewPlayer(dto PlayerDto) (Player, error) {
	if len(strings.TrimSpace(dto.Name)) == 0 {
		return Player{}, errors.New("player name cannot be empty")
	}

	if localslice.HasDuplicate(
		localslice.Map(
			dto.Attributes,
			func(ag metric.AttributeDto) uuid.UUID {
				return ag.Id
			},
		),
	) {
		return Player{}, errors.New("player cannot have duplicate option options")
	}

	return Player{
		id:         PlayerID(uuid.New()),
		name:       generic.Name(dto.Name),
		attributes: localslice.Map(dto.Attributes, metric.ReconstituteAttribute),
	}, nil
}

func (p Player) GetAttributes() []metric.Attribute {
	return p.attributes
}

func ReconstitutePlayer(dto PlayerDto) Player {
	attribute := localslice.Map(dto.Attributes, metric.ReconstituteAttribute)
	return Player{
		id:         PlayerID(dto.Id),
		attributes: attribute,
	}
}
