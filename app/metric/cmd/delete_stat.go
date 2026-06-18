package cmd

import (
	"context"
	"simpleforge/dispatch"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localdispatch"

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

		err = localdispatch.Dispatch(ctx, c.dispatcher, dispatch.MetricChangedEvent{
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

	return DeleteStatOutput{
		Id:   id.UUID(),
		Name: input.Name,
	}, nil
}
