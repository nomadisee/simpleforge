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
	logger := locallog.AppLogger(ctx, domain, "delete_attribute")
	logger.Info("delete attribute started")
	logger.Debug("input", locallog.StructKey, input)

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

		err = localdispatch.Dispatch(ctx, c.dispatcher, event.MetricChangedEvent{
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

	output := DeleteAttributeOutput{
		Id:   id.UUID(),
		Name: input.Name,
	}

	logger.Info(
		"delete attribute completed",
		"attribute_id", output.Id,
		"attribute_name", output.Name,
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
