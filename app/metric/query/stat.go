package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"

	"github.com/google/uuid"
)

type StatRepo interface {
	GetStatByName(ctx context.Context, name generic.Name) (metric.Stat, error)
}

type GetStatByNameInput struct {
	Name string
	Min  *float64
	Max  *float64
}

type GetStatByNameOutput struct {
	Id   uuid.UUID
	Name string
	Min  float64
	Max  float64
}

type GetStatByNameQuery struct {
	statRepo StatRepo
}

func NewGetStatByNameQuery(statRepo StatRepo) GetStatByNameQuery {
	return GetStatByNameQuery{
		statRepo: statRepo,
	}
}

func (q GetStatByNameQuery) Execute(ctx context.Context, input GetStatByNameInput) (GetStatByNameOutput, error) {
	stat, err := q.statRepo.GetStatByName(ctx, generic.Name(input.Name))
	if err != nil {
		return GetStatByNameOutput{}, err
	}

	return GetStatByNameOutput{
		Id:   stat.Id().UUID(),
		Name: stat.Name().String(),
		Min:  stat.ValueRange().Min(),
		Max:  stat.ValueRange().Max(),
	}, nil
}
