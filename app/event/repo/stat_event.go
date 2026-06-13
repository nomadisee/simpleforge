package repo

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/locallib/localerr"

	"github.com/google/uuid"
)

type StatEventDb interface {
	InsertStatEvent(ctx context.Context, statEvent event.StatEventDto) error
	DeleteStatEvent(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
}

type StatEventRepo struct {
	statEventDb StatEventDb
}

func NewStatEventRepo(statEventDb StatEventDb) StatEventRepo {
	return StatEventRepo{
		statEventDb: statEventDb,
	}
}

func (r StatEventRepo) InsertStatEvent(ctx context.Context, statEvent event.StatEvent) (event.StatEvent, error) {
	err := r.statEventDb.InsertStatEvent(ctx, statEvent.Dto())
	if localerr.IsUniqueViolation(err) {
		return event.StatEvent{}, localerr.Conflict("event id has already been used")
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
