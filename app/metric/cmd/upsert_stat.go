package cmd

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/domain/metric"
	event2 "simpleforge/event"
	"simpleforge/locallib/lctx"
	"simpleforge/locallib/ldispatch"
	"simpleforge/locallib/llog"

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
	dispatcher ldispatch.Dispatcher
	statRepo   StatRepo
}

func NewUpsertStatCmd(dispatcher ldispatch.Dispatcher, statRepo StatRepo) UpsertStatCmd {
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

	logger := llog.AppLogger(ctx, domain, "upsert_stat")

	logger.Info("upserting stat", "stat_name", input.Name)
	logger.Debug("input", llog.StructKey, input)
	err = lctx.WithinTx(ctx, func(ctx context.Context) error {
		invalidEventBehavior, err = event.NewInvalidEventBehavior(input.InvalidEventBehavior)
		if err != nil {
			logger.Warn("invalid invalid-event-behavior", llog.ErrorKey, err)
			return err
		}

		stat, err = metric.NewStat(metric.NewStatDto{
			Name:     input.Name,
			MinValue: input.Min,
			MaxValue: input.Max,
		})
		if err != nil {
			logger.Warn("invalid stat", llog.ErrorKey, err)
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
			logger.Warn("invalid metric", llog.ErrorKey, err)
			return err
		}

		err = ldispatch.Dispatch(ctx, c.dispatcher, event2.MetricChangedEvent{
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

	output := UpsertStatOutput{
		Id:   stat.Id().UUID(),
		Name: stat.Name().String(),
		Min:  valueRange.Min(),
		Max:  valueRange.Max(),
	}

	logger.Info("upserted stat", "stat_id", output.Id, "stat_name", output.Name, llog.DurationMsKey, llog.RequestDurationMs(ctx))
	logger.Debug("output", llog.StructKey, output)

	return output, nil
}
