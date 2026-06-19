package cmd

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/domain/metric"
	event2 "simpleforge/event"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localdispatch"
	"simpleforge/locallib/locallog"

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

	logger := locallog.AppLogger(ctx, domain, "upsert_stat")

	logger.Info("upserting stat", "stat_name", input.Name)
	logger.Debug("input", locallog.StructKey, input)
	err = localctx.WithinTx(ctx, func(ctx context.Context) error {
		invalidEventBehavior, err = event.NewInvalidEventBehavior(input.InvalidEventBehavior)
		if err != nil {
			logger.Warn("invalid invalid-event-behavior", locallog.ErrorKey, err)
			return err
		}

		stat, err = metric.NewStat(metric.NewStatDto{
			Name:     input.Name,
			MinValue: input.Min,
			MaxValue: input.Max,
		})
		if err != nil {
			logger.Warn("invalid stat", locallog.ErrorKey, err)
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
			logger.Warn("invalid metric", locallog.ErrorKey, err)
			return err
		}

		err = localdispatch.Dispatch(ctx, c.dispatcher, event2.MetricChangedEvent{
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

	logger.Info("upserted stat", "stat_id", output.Id, "stat_name", output.Name, locallog.DurationMsKey, locallog.RequestDurationMs(ctx))
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
