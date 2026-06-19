package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/locallog"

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
	logger := locallog.AppLogger(ctx, domain, "get_stat")
	logger.Info("get stat started")
	logger.Debug("input", locallog.StructKey, input)

	stat, err := q.statRepo.GetStatByName(ctx, generic.Name(input.Name))
	if err != nil {
		return GetStatByNameOutput{}, err
	}

	output := GetStatByNameOutput{
		Id:   stat.Id().UUID(),
		Name: stat.Name().String(),
		Min:  stat.ValueRange().Min(),
		Max:  stat.ValueRange().Max(),
	}

	logger.Info(
		"get stat completed",
		"stat_id", output.Id,
		"stat_name", output.Name,
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
