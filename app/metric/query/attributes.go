package query

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/locallog"
	"simpleforge/locallib/localslice"
)

type AttributesRepo interface {
	GetAttributes(ctx context.Context) ([]metric.Attribute, error)
}

type GetAttributesOutput struct {
	Attributes []GetAttributeByNameOutput
}

type AttributesQuery struct {
	attributeRepo AttributesRepo
}

func NewAttributesQuery(attributesRepo AttributesRepo) AttributesQuery {
	return AttributesQuery{
		attributeRepo: attributesRepo,
	}
}

func (c AttributesQuery) Execute(ctx context.Context) (GetAttributesOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "get_attributes")
	logger.Info("get attributes started")

	attributes, err := c.attributeRepo.GetAttributes(ctx)
	if err != nil {
		return GetAttributesOutput{}, err
	}

	output := GetAttributesOutput{
		Attributes: localslice.Map(attributes, c.AttributeToGetAttributeOutput),
	}

	logger.Info(
		"get attributes completed",
		"result_count", len(output.Attributes),
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}

func (c AttributesQuery) AttributeToGetAttributeOutput(attribute metric.Attribute) GetAttributeByNameOutput {
	return GetAttributeByNameOutput{
		Id:   attribute.Id().UUID(),
		Name: attribute.Name().String(),
		Options: localslice.Map(
			attribute.Options(),
			func(o metric.AttributeOption) GetAttributeByNameOptionOutput {
				return GetAttributeByNameOptionOutput{
					Id:       o.Id().UUID(),
					Name:     o.Name().String(),
					Ordering: o.Ordering(),
				}
			},
		),
	}
}
