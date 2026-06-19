package query

import (
	"context"
	"simpleforge/domain/player"
	"simpleforge/locallib/locallog"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type StatValuesRepo interface {
	GetStatValues(ctx context.Context, playerId player.PlayerId) ([]player.StatValueDto, error)
}

type GetStatValuesInput struct {
	PlayerId uuid.UUID
}

type GetStatValuesValueOutput struct {
	Name  string
	Value float64
}

type GetStatValuesOutput struct {
	PlayerId uuid.UUID
	Values   []GetStatValuesValueOutput
}

type GetStatValuesQuery struct {
	statValueRepo StatValuesRepo
}

func NewGetStatValuesQuery(statValueRepo StatValuesRepo) GetStatValuesQuery {
	return GetStatValuesQuery{
		statValueRepo: statValueRepo,
	}
}

func (q GetStatValuesQuery) Execute(ctx context.Context, input GetStatValuesInput) (GetStatValuesOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "get_stat_values")
	logger.Info("get stat values started")
	logger.Debug("input", locallog.StructKey, input)

	statValues, err := q.statValueRepo.GetStatValues(ctx, player.PlayerId(input.PlayerId))
	if err != nil {
		return GetStatValuesOutput{}, err
	}

	output := GetStatValuesOutput{
		PlayerId: input.PlayerId,
		Values: localslice.Map(statValues, func(value player.StatValueDto) GetStatValuesValueOutput {
			return GetStatValuesValueOutput{
				Name:  value.Name,
				Value: value.Value,
			}
		}),
	}

	logger.Info(
		"get stat values completed",
		"player_id", output.PlayerId,
		"result_count", len(output.Values),
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
