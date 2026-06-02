package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/player"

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
	statValue, err := q.statValueRepo.GetStatValue(ctx, player.PlayerId(input.PlayerId), generic.Name(input.StatName))
	if err != nil {
		return GetStatValueOutput{}, err
	}

	return GetStatValueOutput{
		PlayerId: statValue.PlayerId,
		StatName: statValue.StatName,
		Value:    statValue.Value,
	}, nil
}
