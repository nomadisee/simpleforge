package repo

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"

	"github.com/google/uuid"
)

type statDb interface {
	GetStats(ctx context.Context) ([]metric.StatDto, error)
	GetStatByName(ctx context.Context, name string) (metric.StatDto, error)
}

type StatEventDb interface {
	InsertStatEvent(ctx context.Context, statEvent event.StatEventDto) error
	DeleteStatEvent(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
	GetStatEventsByPlayer(ctx context.Context, playerId uuid.UUID, statName *string, limit int, offset int) ([]event.StatEventSearchDto, error)
}

type StatEventRepo struct {
	statDb      statDb
	statEventDb StatEventDb
}

func NewStatEventRepo(statDb statDb, statEventDb StatEventDb) StatEventRepo {
	return StatEventRepo{
		statDb:      statDb,
		statEventDb: statEventDb,
	}
}

func (r StatEventRepo) InsertStatEvent(ctx context.Context, statEvent event.StatEvent) (event.StatEvent, error) {
	err := r.statEventDb.InsertStatEvent(ctx, statEvent.Dto())
	if localerr.IsUniqueViolation(err) {
		return event.StatEvent{}, localerr.Conflict("event id has already been used", "try again later")
	}
	if err != nil {
		return event.StatEvent{}, err
	}

	return statEvent, nil
}

func (r StatEventRepo) DeleteStatEvent(ctx context.Context, id event.StatEventId) (event.StatEventId, error) {
	deletedId, err := r.statEventDb.DeleteStatEvent(ctx, id.UUID())
	if err != nil {
		return event.StatEventId{}, err
	}

	return event.StatEventId(deletedId), nil
}

func (r StatEventRepo) GetStatEventsByPlayer(ctx context.Context, playerId uuid.UUID, statName *string, limit int, offset int) ([]event.StatEventSearchDto, error) {
	statEvents, err := r.statEventDb.GetStatEventsByPlayer(ctx, playerId, statName, limit, offset)
	if err != nil {
		return nil, err
	}

	return statEvents, nil
}
