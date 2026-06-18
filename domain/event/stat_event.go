package event

import (
	"fmt"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"
	"simpleforge/locallib/localerr"

	"github.com/google/uuid"
)

type StatEventDto struct {
	Id       uuid.UUID
	PlayerId uuid.UUID
	Stat     metric.StatDto
	Value    float64
}
type NewStatEventDto struct {
	PlayerId uuid.UUID
	Stat     metric.Stat
	Value    float64
}

type StatEvent struct {
	id       StatEventId
	playerId player.PlayerId
	stat     metric.Stat
	value    generic.Number
}

func NewStatEvent(dto NewStatEventDto) (StatEvent, error) {
	if !dto.Stat.IsValidValue(generic.Number(dto.Value)) {
		return StatEvent{}, localerr.Validationf(
			"invalid value for stat %q",
			fmt.Sprintf("verify that value is between %f and %f",
				dto.Stat.ValueRange().Min(),
				dto.Stat.ValueRange().Max(),
			),
			dto.Stat.Name(),
		)
	}

	return StatEvent{
		id:       StatEventId(uuid.New()),
		playerId: player.PlayerId(dto.PlayerId),
		stat:     dto.Stat,
		value:    generic.Number(dto.Value),
	}, nil
}

func (e StatEvent) Id() StatEventId {
	return e.id
}

func (e StatEvent) PlayerId() player.PlayerId {
	return e.playerId
}

func (e StatEvent) Stat() metric.Stat {
	return e.stat
}

func (e StatEvent) Value() generic.Number {
	return e.value
}

func (e StatEvent) Dto() StatEventDto {
	return StatEventDto{
		Id:       e.id.UUID(),
		PlayerId: e.playerId.UUID(),
		Stat:     e.stat.Dto(),
		Value:    float64(e.value),
	}
}

func ReconstituteStatEvent(dto StatEventDto) StatEvent {
	return StatEvent{
		id:       StatEventId(dto.Id),
		playerId: player.PlayerId(dto.PlayerId),
		stat:     metric.ReconstituteStat(dto.Stat),
		value:    generic.Number(dto.Value),
	}
}
