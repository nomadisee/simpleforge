package cmd

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type AttributeRepo interface {
	InsertAttribute(ctx context.Context, attribute metric.Attribute) (metric.Attribute, error)
}

type CreateAttributeOptionInput struct {
	Name      string
	Ordering  int
	IsDefault bool
}

type CreateAttributeInput struct {
	Name    string
	Options []CreateAttributeOptionInput
}

type CreateAttributeOptionOutput struct {
	OptionId  uuid.UUID
	Name      string
	Ordering  int
	IsDefault bool
}

type CreateAttributeOutput struct {
	Id      uuid.UUID
	Name    string
	Options []CreateAttributeOptionOutput
}

type CreateAttributeCmd struct {
	attributeRepo AttributeRepo
}

func NewCreateAttributeCmd(attributeRepo AttributeRepo) CreateAttributeCmd {
	return CreateAttributeCmd{
		attributeRepo: attributeRepo,
	}
}

func (c CreateAttributeCmd) Execute(ctx context.Context, input CreateAttributeInput) (CreateAttributeOutput, error) {
	attribute, err := metric.NewAttribute(metric.AttributeDto{
		Name: input.Name,
		Options: localslice.Map(input.Options, func(a CreateAttributeOptionInput) metric.AttributeOptionDto {
			return metric.AttributeOptionDto{
				Name:      a.Name,
				Ordering:  a.Ordering,
				IsDefault: a.IsDefault,
			}
		}),
	})
	if err != nil {
		return CreateAttributeOutput{}, err
	}

	attribute, err = c.attributeRepo.InsertAttribute(ctx, attribute)
	if err != nil {
		return CreateAttributeOutput{}, err
	}

	return CreateAttributeOutput{
		Id:   attribute.Id().UUID(),
		Name: attribute.Name().String(),
		Options: localslice.Map(
			attribute.Options(),
			func(option metric.AttributeOption) CreateAttributeOptionOutput {
				return CreateAttributeOptionOutput{
					OptionId:  option.Id().UUID(),
					Name:      option.Name().String(),
					Ordering:  option.Ordering(),
					IsDefault: option.IsDefault(),
				}
			},
		),
	}, nil
}
