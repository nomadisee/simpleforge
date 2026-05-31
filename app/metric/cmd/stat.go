package cmd

import (
	"context"
	"simpleforge/domain/metric"

	"github.com/google/uuid"
)

type StatRepo interface {
	InsertStat(ctx context.Context, stat metric.Stat) (metric.Stat, error)
}

type CreateStatInput struct {
	Name string
	Min  *float64
	Max  *float64
}

type CreateStatOutput struct {
	Id   uuid.UUID
	Name string
	Min  float64
	Max  float64
}

type CreateStatCmd struct {
	statRepo StatRepo
}

func NewCreateStatCmd(statRepo StatRepo) CreateStatCmd {
	return CreateStatCmd{
		statRepo: statRepo,
	}
}

func (c CreateStatCmd) Execute(ctx context.Context, input CreateStatInput) (CreateStatOutput, error) {
	stat, err := metric.NewStat(metric.NewStatDto{
		Name:     input.Name,
		MinValue: input.Min,
		MaxValue: input.Max,
	})
	if err != nil {
		return CreateStatOutput{}, err
	}

	stat, err = c.statRepo.InsertStat(ctx, stat)
	if err != nil {
		return CreateStatOutput{}, err
	}

	valueRange := stat.ValueRange()

	return CreateStatOutput{
		Id:   stat.Id().UUID(),
		Name: stat.Name().String(),
		Min:  valueRange.Min(),
		Max:  valueRange.Max(),
	}, nil
}
