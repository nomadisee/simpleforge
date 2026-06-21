package cmd

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/event"
	"simpleforge/locallib/lctx"
	"simpleforge/locallib/ldispatch"
	"simpleforge/locallib/llog"

	"github.com/google/uuid"
)

type DeleteStatRepo interface {
	DeleteStat(ctx context.Context, name generic.Name) (metric.StatId, error)
}

type DeleteStatInput struct {
	Name string
}

type DeleteStatOutput struct {
	Id   uuid.UUID
	Name string
}

type DeleteStatCmd struct {
	dispatcher     ldispatch.Dispatcher
	deleteStatRepo DeleteStatRepo
}

func NewDeleteStatCmd(dispatcher ldispatch.Dispatcher, deleteStatRepo DeleteStatRepo) DeleteStatCmd {
	return DeleteStatCmd{
		dispatcher:     dispatcher,
		deleteStatRepo: deleteStatRepo,
	}
}

func (c DeleteStatCmd) Execute(ctx context.Context, input DeleteStatInput) (DeleteStatOutput, error) {
	logger := llog.AppLogger(ctx, domain, "delete_stat")
	logger.Info("delete stat started")
	logger.Debug("input", llog.StructKey, input)

	var id metric.StatId
	var m metric.Metric
	var err error

	err = lctx.WithinTx(ctx, func(ctx context.Context) error {
		id, err = c.deleteStatRepo.DeleteStat(ctx, generic.Name(input.Name))
		if err != nil {
			return err
		}

		m, err = metric.NewMetric(metric.MetricDto{
			MetricType: metric.StatMetric.String(),
			Name:       input.Name,
		})
		if err != nil {
			return err
		}

		err = ldispatch.Dispatch(ctx, c.dispatcher, event.MetricChangedEvent{
			OldMetric: m,
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return DeleteStatOutput{}, err
	}

	output := DeleteStatOutput{
		Id:   id.UUID(),
		Name: input.Name,
	}

	logger.Info(
		"delete stat completed",
		"stat_id", output.Id,
		"stat_name", output.Name,
		llog.DurationMsKey, llog.RequestDurationMs(ctx),
	)
	logger.Debug("output", llog.StructKey, output)

	return output, nil
}
