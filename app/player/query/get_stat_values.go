package query

import (
	"context"
	"simpleforge/domain/player"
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
	statValues, err := q.statValueRepo.GetStatValues(ctx, player.PlayerId(input.PlayerId))
	if err != nil {
		return GetStatValuesOutput{}, err
	}

	return GetStatValuesOutput{
		PlayerId: input.PlayerId,
		Values: localslice.Map(statValues, func(value player.StatValueDto) GetStatValuesValueOutput {
			return GetStatValuesValueOutput{
				Name:  value.Name,
				Value: value.Value,
			}
		}),
	}, nil
}
