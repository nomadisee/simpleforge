package cmdrepo

import (
	"context"
	"simpleforge/domain/player"
	"simpleforge/locallib/localerr"
)

type PlayerStatEventDb interface {
	InsertPlayerStatEvent(ctx context.Context, playerStatEvent player.PlayerStatEvent) error
}

type PlayerStatEventRepo struct {
	playerStatEventDb PlayerStatEventDb
}

func NewPlayerStatEventRepo(playerStatEventDb PlayerStatEventDb) PlayerStatEventRepo {
	return PlayerStatEventRepo{
		playerStatEventDb: playerStatEventDb,
	}
}

func (r PlayerStatEventRepo) InsertPlayerStatEvent(ctx context.Context, playerStatEvent player.PlayerStatEvent) (player.PlayerStatEvent, error) {
	err := r.playerStatEventDb.InsertPlayerStatEvent(ctx, playerStatEvent)
	if localerr.IsUniqueViolation(err) {
		return player.PlayerStatEvent{}, localerr.Conflict("event id has already been used")
	}
	if err != nil {
		return player.PlayerStatEvent{}, err
	}

	return playerStatEvent, nil
}
