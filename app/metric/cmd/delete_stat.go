package cmd

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/event"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localdispatch"
	"simpleforge/locallib/locallog"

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
	dispatcher     localdispatch.Dispatcher
	deleteStatRepo DeleteStatRepo
}

func NewDeleteStatCmd(dispatcher localdispatch.Dispatcher, deleteStatRepo DeleteStatRepo) DeleteStatCmd {
	return DeleteStatCmd{
		dispatcher:     dispatcher,
		deleteStatRepo: deleteStatRepo,
	}
}

func (c DeleteStatCmd) Execute(ctx context.Context, input DeleteStatInput) (DeleteStatOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "delete_stat")
	logger.Info("delete stat started")
	logger.Debug("input", locallog.StructKey, input)

	var id metric.StatId
	var m metric.Metric
	var err error

	err = localctx.WithinTx(ctx, func(ctx context.Context) error {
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

		err = localdispatch.Dispatch(ctx, c.dispatcher, event.MetricChangedEvent{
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
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
