package repo

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/player"
	"simpleforge/locallib/locallog"

	"github.com/google/uuid"
)

type statValueDb interface {
	GetStatValue(ctx context.Context, playerId uuid.UUID, statName string) (player.StatValueDto, error)
	GetStatValues(ctx context.Context, playerId uuid.UUID) ([]player.StatValueDto, error)
}

type StatValueRepo struct {
	statValueDb statValueDb
}

func NewStatValueRepo(statValueDb statValueDb) StatValueRepo {
	return StatValueRepo{
		statValueDb: statValueDb,
	}
}

func (c StatValueRepo) GetStatValues(ctx context.Context, playerId player.PlayerId) ([]player.StatValueDto, error) {
	logger := locallog.AppLogger(ctx, domain, "get_stat_values")

	statValues, err := c.statValueDb.GetStatValues(ctx, playerId.UUID())
	if err != nil {
		logger.Error("failed to get stat values", locallog.ErrorKey, err)
		return nil, err
	}

	return statValues, nil
}

func (c StatValueRepo) GetStatValue(ctx context.Context, playerId player.PlayerId, statName generic.Name) (player.StatValueDto, error) {
	logger := locallog.AppLogger(ctx, domain, "get_stat_value")

	statValue, err := c.statValueDb.GetStatValue(ctx, playerId.UUID(), statName.String())
	if err != nil {
		logger.Error("failed to get stat value", locallog.ErrorKey, err)
		return player.StatValueDto{}, err
	}

	return statValue, nil
}
