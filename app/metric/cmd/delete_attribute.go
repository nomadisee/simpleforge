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

type DeleteAttributeRepo interface {
	DeleteAttribute(ctx context.Context, name generic.Name) (metric.AttributeId, error)
}

type DeleteAttributeInput struct {
	Name string
}

type DeleteAttributeOutput struct {
	Id   uuid.UUID
	Name string
}

type DeleteAttributeCmd struct {
	dispatcher          localdispatch.Dispatcher
	deleteAttributeRepo DeleteAttributeRepo
}

func NewDeleteAttributeCmd(dispatcher localdispatch.Dispatcher, deleteAttributeRepo DeleteAttributeRepo) DeleteAttributeCmd {
	return DeleteAttributeCmd{
		dispatcher:          dispatcher,
		deleteAttributeRepo: deleteAttributeRepo,
	}
}

func (c DeleteAttributeCmd) Execute(ctx context.Context, input DeleteAttributeInput) (DeleteAttributeOutput, error) {
	var id metric.AttributeId
	var m metric.Metric
	var err error

	err = localctx.WithinTx(ctx, func(ctx context.Context) error {
		id, err = c.deleteAttributeRepo.DeleteAttribute(ctx, generic.Name(input.Name))
		if err != nil {
			return err
		}

		m, err = metric.NewMetric(metric.MetricDto{
			MetricType: metric.AttributeMetric.String(),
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
		return DeleteAttributeOutput{}, err
	}

	return DeleteAttributeOutput{
		Id:   id.UUID(),
		Name: input.Name,
	}, nil
}
