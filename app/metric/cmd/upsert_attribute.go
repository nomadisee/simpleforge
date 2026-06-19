package cmd

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/event"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localdispatch"
	"simpleforge/locallib/locallog"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type AttributeRepo interface {
	UpsertAttribute(ctx context.Context, attribute metric.Attribute) (metric.Attribute, error)
}

type UpsertAttributeOptionInput struct {
	Name     string
	Ordering int
}

type UpsertAttributeInput struct {
	Name    string
	Options []UpsertAttributeOptionInput
}

type UpsertAttributeOptionOutput struct {
	OptionId uuid.UUID
	Name     string
	Ordering int
}

type UpsertAttributeOutput struct {
	Id      uuid.UUID
	Name    string
	Options []UpsertAttributeOptionOutput
}

type UpsertAttributeCmd struct {
	dispatcher    localdispatch.Dispatcher
	attributeRepo AttributeRepo
}

func NewUpsertAttributeCmd(dispatcher localdispatch.Dispatcher, attributeRepo AttributeRepo) UpsertAttributeCmd {
	return UpsertAttributeCmd{
		dispatcher:    dispatcher,
		attributeRepo: attributeRepo,
	}
}

func (c UpsertAttributeCmd) Execute(ctx context.Context, input UpsertAttributeInput) (UpsertAttributeOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "upsert_attribute")
	logger.Info("upsert attribute started")
	logger.Debug("input", locallog.StructKey, input)

	var attribute metric.Attribute
	var m metric.Metric
	var err error

	err = localctx.WithinTx(ctx, func(ctx context.Context) error {
		attribute, err = metric.NewAttribute(metric.AttributeDto{
			Name: input.Name,
			Options: localslice.Map(input.Options, func(a UpsertAttributeOptionInput) metric.AttributeOptionDto {
				return metric.AttributeOptionDto{
					Name:     a.Name,
					Ordering: a.Ordering,
				}
			}),
		})
		if err != nil {
			return err
		}

		attribute, err = c.attributeRepo.UpsertAttribute(ctx, attribute)
		if err != nil {
			return err
		}

		m, err = metric.NewMetric(metric.MetricDto{
			MetricType: metric.AttributeMetric.String(),
			Name:       attribute.Name().String(),
		})
		if err != nil {
			return err
		}

		err = localdispatch.Dispatch(ctx, c.dispatcher, event.MetricChangedEvent{
			OldMetric: m,
			Attribute: &attribute,
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return UpsertAttributeOutput{}, err
	}

	output := UpsertAttributeOutput{
		Id:   attribute.Id().UUID(),
		Name: attribute.Name().String(),
		Options: localslice.Map(
			attribute.Options(),
			func(option metric.AttributeOption) UpsertAttributeOptionOutput {
				return UpsertAttributeOptionOutput{
					OptionId: option.Id().UUID(),
					Name:     option.Name().String(),
					Ordering: option.Ordering(),
				}
			},
		),
	}

	logger.Info(
		"upsert attribute completed",
		"attribute_id", output.Id,
		"attribute_name", output.Name,
		"result_count", len(output.Options),
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
