package cmdrepo

import (
	"context"
	"simpleforge/domain/player"
	"simpleforge/locallib/localerr"
)

type StatEventDb interface {
	InsertStatEvent(ctx context.Context, statEvent player.StatEventDto) error
}

type StatEventRepo struct {
	statEventDb StatEventDb
}

func NewStatEventRepo(statEventDb StatEventDb) StatEventRepo {
	return StatEventRepo{
		statEventDb: statEventDb,
	}
}

func (r StatEventRepo) InsertStatEvent(ctx context.Context, statEvent player.StatEvent) (player.StatEvent, error) {
	err := r.statEventDb.InsertStatEvent(ctx, statEvent.Dto())
	if localerr.IsUniqueViolation(err) {
		return player.StatEvent{}, localerr.Conflict("event id has already been used")
	}
	if err != nil {
		return player.StatEvent{}, err
	}

	return statEvent, nil
}
