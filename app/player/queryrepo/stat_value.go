package queryrepo

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/player"

	"github.com/google/uuid"
)

type statValueDb interface {
	GetStatValue(ctx context.Context, playerId uuid.UUID, statName string) (player.StatValueDto, error)
}

type StatValueRepo struct {
	statValueDb statValueDb
}

func NewStatValueRepo(statValueDb statValueDb) StatValueRepo {
	return StatValueRepo{
		statValueDb: statValueDb,
	}
}

func (c StatValueRepo) GetStatValue(ctx context.Context, playerId player.PlayerId, statName generic.Name) (player.StatValueDto, error) {
	return c.statValueDb.GetStatValue(ctx, playerId.UUID(), statName.String())
}
