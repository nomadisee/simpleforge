package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/player"
)

type statValueDb interface {
	GetStatValue(ctx context.Context, playerId player.PlayerID, statName generic.Name) (player.StatValueDto, error)
}

type StatValueRepo struct {
	statValueDb statValueDb
}

func NewStatValueRepo(statValueDb statValueDb) StatValueRepo {
	return StatValueRepo{
		statValueDb: statValueDb,
	}
}

func (c StatValueRepo) GetStatValue(ctx context.Context, playerId player.PlayerID, statName generic.Name) (player.StatValueDto, error) {
	return c.statValueDb.GetStatValue(ctx, playerId, statName)
}
