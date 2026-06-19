package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/player"
	"simpleforge/locallib/locallog"

	"github.com/google/uuid"
)

type StatValueRepo interface {
	GetStatValue(ctx context.Context, playerId player.PlayerId, statName generic.Name) (player.StatValueDto, error)
}

type GetStatValueInput struct {
	PlayerId uuid.UUID
	StatName string
}

type GetStatValueOutput struct {
	PlayerId uuid.UUID
	StatName string
	Value    float64
}

type GetStatValueQuery struct {
	statValueRepo StatValueRepo
}

func NewGetStatValueQuery(statValueRepo StatValueRepo) GetStatValueQuery {
	return GetStatValueQuery{
		statValueRepo: statValueRepo,
	}
}

func (q GetStatValueQuery) Execute(ctx context.Context, input GetStatValueInput) (GetStatValueOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "get_stat_value")
	logger.Info("get stat value started")
	logger.Debug("input", locallog.StructKey, input)

	statValue, err := q.statValueRepo.GetStatValue(ctx, player.PlayerId(input.PlayerId), generic.Name(input.StatName))
	if err != nil {
		return GetStatValueOutput{}, err
	}

	output := GetStatValueOutput{
		PlayerId: statValue.PlayerId,
		StatName: statValue.Name,
		Value:    statValue.Value,
	}

	logger.Info(
		"get stat value completed",
		"player_id", output.PlayerId,
		"stat_name", output.StatName,
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
