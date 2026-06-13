package cmd

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/domain/metric"

	"github.com/google/uuid"
)

type StatRepo interface {
	UpsertStat(
		ctx context.Context,
		stat metric.Stat,
		invalidEventBehavior event.InvalidEventBehavior,
	) (metric.Stat, error)
}

type UpsertStatInput struct {
	Name                 string
	Min                  *float64
	Max                  *float64
	InvalidEventBehavior string
}

type UpsertStatOutput struct {
	Id   uuid.UUID
	Name string
	Min  float64
	Max  float64
}

type UpsertStatCmd struct {
	statRepo StatRepo
}

func NewUpsertStatCmd(statRepo StatRepo) UpsertStatCmd {
	return UpsertStatCmd{
		statRepo: statRepo,
	}
}

func (c UpsertStatCmd) Execute(ctx context.Context, input UpsertStatInput) (UpsertStatOutput, error) {
	invalidEventBehavior, err := event.NewInvalidEventBehavior(input.InvalidEventBehavior)
	if err != nil {
		return UpsertStatOutput{}, err
	}

	stat, err := metric.NewStat(metric.NewStatDto{
		Name:     input.Name,
		MinValue: input.Min,
		MaxValue: input.Max,
	})
	if err != nil {
		return UpsertStatOutput{}, err
	}

	stat, err = c.statRepo.UpsertStat(ctx, stat, invalidEventBehavior)
	if err != nil {
		return UpsertStatOutput{}, err
	}

	valueRange := stat.ValueRange()

	return UpsertStatOutput{
		Id:   stat.Id().UUID(),
		Name: stat.Name().String(),
		Min:  valueRange.Min(),
		Max:  valueRange.Max(),
	}, nil
}
