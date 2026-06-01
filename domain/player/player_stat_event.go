package player

import (
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"

	"github.com/google/uuid"
)

type PlayerStatEventDto struct {
	Id       uuid.UUID
	PlayerId uuid.UUID
	Stat     metric.StatDto
	Value    float64
}
type NewPlayerStatEventDto struct {
	PlayerId uuid.UUID
	Stat     metric.Stat
	Value    float64
}

type PlayerStatEvent struct {
	id       PlayerStatEventId
	playerId PlayerID
	stat     metric.Stat
	value    generic.Number
}

func NewPlayerStatEvent(dto NewPlayerStatEventDto) (PlayerStatEvent, error) {
	if !dto.Stat.IsValidValue(generic.Number(dto.Value)) {
		return PlayerStatEvent{}, localerr.Validationf("invalid value for stat %q", dto.Stat.Name)
	}

	return PlayerStatEvent{
		id:       PlayerStatEventId(uuid.New()),
		playerId: PlayerID(dto.PlayerId),
		stat:     dto.Stat,
		value:    generic.Number(dto.Value),
	}, nil
}

func (e PlayerStatEvent) Id() PlayerStatEventId {
	return e.id
}

func (e PlayerStatEvent) PlayerId() PlayerID {
	return e.playerId
}

func (e PlayerStatEvent) Stat() metric.Stat {
	return e.stat
}

func (e PlayerStatEvent) Value() generic.Number {
	return e.value
}

func (e PlayerStatEvent) Dto() PlayerStatEventDto {
	return PlayerStatEventDto{
		Id:       e.id.UUID(),
		PlayerId: e.playerId.UUID(),
		Stat:     e.stat.Dto(),
		Value:    float64(e.value),
	}
}

func ReconstitutePlayerStatEvent(dto PlayerStatEventDto) PlayerStatEvent {
	return PlayerStatEvent{
		id:       PlayerStatEventId(dto.Id),
		playerId: PlayerID(dto.PlayerId),
		stat:     metric.ReconstituteStat(dto.Stat),
		value:    generic.Number(dto.Value),
	}
}
