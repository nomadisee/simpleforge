package query

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/locallib/localslice"
	"time"

	"github.com/google/uuid"
)

type StatEventsRepo interface {
	GetStatEventsByPlayer(ctx context.Context, playerId uuid.UUID, statName *string, limit int, offset int) ([]event.StatEventSearchDto, error)
}

type GetStatEventsInput struct {
	PlayerId uuid.UUID
	StatName *string
	Limit    int
	Offset   int
}

type GetStatEventOutput struct {
	Id        uuid.UUID
	StatName  string
	Value     float64
	CreatedAt time.Time
}

type GetStatEventsOutput struct {
	PlayerId   uuid.UUID
	StatEvents []GetStatEventOutput
}

type StatEventsQuery struct {
	statEventsRepo StatEventsRepo
}

func NewStatEventsQuery(statsRepo StatEventsRepo) StatEventsQuery {
	return StatEventsQuery{
		statEventsRepo: statsRepo,
	}
}

func (q StatEventsQuery) Execute(ctx context.Context, input GetStatEventsInput) (GetStatEventsOutput, error) {
	stats, err := q.statEventsRepo.GetStatEventsByPlayer(ctx, input.PlayerId, input.StatName, input.Limit, input.Offset)
	if err != nil {
		return GetStatEventsOutput{}, err
	}

	return GetStatEventsOutput{
		PlayerId:   input.PlayerId,
		StatEvents: localslice.Map(stats, q.statToGetStatEventsByNameOutput),
	}, nil
}

func (q StatEventsQuery) statToGetStatEventsByNameOutput(stat event.StatEventSearchDto) GetStatEventOutput {
	return GetStatEventOutput{
		Id:        stat.Id,
		StatName:  stat.StatName,
		Value:     stat.Value,
		CreatedAt: stat.CreatedAt,
	}
}
