package repo

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/locallib/localerr"
)

type StatEventDb interface {
	InsertStatEvent(ctx context.Context, statEvent event.StatEventDto) error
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
