package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/locallog"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type AttributeRepo interface {
	GetAttributeByName(ctx context.Context, name generic.Name) (metric.Attribute, error)
}

type GetAttributeByNameInput struct {
	Name string
}

type GetAttributeByNameOptionOutput struct {
	Id       uuid.UUID
	Name     string
	Ordering int
}

type GetAttributeByNameOutput struct {
	Id      uuid.UUID
	Name    string
	Options []GetAttributeByNameOptionOutput
}

type AttributeQuery struct {
	attributeRepo AttributeRepo
}

func NewAttributeQuery(attributeRepo AttributeRepo) AttributeQuery {
	return AttributeQuery{
		attributeRepo: attributeRepo,
	}
}

func (c AttributeQuery) Execute(ctx context.Context, input GetAttributeByNameInput) (GetAttributeByNameOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "get_attribute")
	logger.Info("get attribute started")
	logger.Debug("input", locallog.StructKey, input)

	attribute, err := c.attributeRepo.GetAttributeByName(ctx, generic.Name(input.Name))
	if err != nil {
		return GetAttributeByNameOutput{}, err
	}

	output := GetAttributeByNameOutput{
		Id:   attribute.Id().UUID(),
		Name: attribute.Name().String(),
		Options: localslice.Map(
			attribute.Options(),
			func(a metric.AttributeOption) GetAttributeByNameOptionOutput {
				return GetAttributeByNameOptionOutput{
					Id:       a.Id().UUID(),
					Name:     a.Name().String(),
					Ordering: a.Ordering(),
				}
			},
		),
	}

	logger.Info(
		"get attribute completed",
		"attribute_id", output.Id,
		"attribute_name", output.Name,
		"result_count", len(output.Options),
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
