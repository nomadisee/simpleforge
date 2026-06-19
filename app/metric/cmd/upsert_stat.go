package cmd

import (
	"context"
	"simpleforge/dispatch"
	"simpleforge/domain/event"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localdispatch"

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
	dispatcher localdispatch.Dispatcher
	statRepo   StatRepo
}

func NewUpsertStatCmd(dispatcher localdispatch.Dispatcher, statRepo StatRepo) UpsertStatCmd {
	return UpsertStatCmd{
		dispatcher: dispatcher,
		statRepo:   statRepo,
	}
}

func (c UpsertStatCmd) Execute(ctx context.Context, input UpsertStatInput) (UpsertStatOutput, error) {
	var stat metric.Stat
	var m metric.Metric
	var invalidEventBehavior event.InvalidEventBehavior
	var err error

	//localctx.UniversalLogger(ctx).Info("create stat event")
	localctx.DomainLogger(ctx, "metric").Info("create stat event")
	localctx.DomainLogger(ctx, "metric").Info("create stat event")

	err = localctx.WithinTx(ctx, func(ctx context.Context) error {
		invalidEventBehavior, err = event.NewInvalidEventBehavior(input.InvalidEventBehavior)
		if err != nil {
			return err
		}

		stat, err = metric.NewStat(metric.NewStatDto{
			Name:     input.Name,
			MinValue: input.Min,
			MaxValue: input.Max,
		})
		if err != nil {
			return err
		}

		stat, err = c.statRepo.UpsertStat(ctx, stat, invalidEventBehavior)
		if err != nil {
			return err
		}

		m, err = metric.NewMetric(metric.MetricDto{
			MetricType: metric.StatMetric.String(),
			Name:       stat.Name().String(),
		})
		if err != nil {
			return err
		}

		err = localdispatch.Dispatch(ctx, c.dispatcher, dispatch.MetricChangedEvent{
			OldMetric: m,
			Stat:      &stat,
		})
		if err != nil {
			return err
		}

		return nil
	})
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
