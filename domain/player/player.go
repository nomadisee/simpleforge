package player

import (
	"simpleforge/domain/generic"
	"simpleforge/locallib/localerr"
	"strings"

	"github.com/google/uuid"
)

type PlayerDto struct {
	Id   uuid.UUID
	Name string
}

type Player struct {
	id   PlayerId
	name generic.Name
}

func NewPlayer(dto PlayerDto) (Player, error) {
	if len(strings.TrimSpace(dto.Name)) == 0 {
		return Player{}, localerr.Validation("player name cannot be empty", "use a name that is neither spaces nor \"\"")
	}

	return Player{
		id:   PlayerId(uuid.New()),
		name: generic.Name(dto.Name),
	}, nil
}

func (p *Player) SetId(id PlayerId) {
	p.id = id
}

func (p *Player) Id() PlayerId {
	return p.id
}

func (p *Player) Name() generic.Name {
	return p.name
}

func (p *Player) Dto() PlayerDto {
	return PlayerDto{
		Id:   p.id.UUID(),
		Name: p.name.String(),
	}
}

func ReconstitutePlayer(dto PlayerDto) Player {
	return Player{
		id:   PlayerId(dto.Id),
		name: generic.Name(dto.Name),
	}
}
