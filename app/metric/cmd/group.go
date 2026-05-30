package cmd

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type AttributeRepo interface {
	InsertAttribute(ctx context.Context, attributeGroup metric.Attribute) (metric.Attribute, error)
}

type CreateAttributeOptionInput struct {
	Name      string
	Ordering  int
	IsDefault bool
}

type CreateAttributeInput struct {
	Name              string
	Options           []CreateAttributeOptionInput
	DefaultOptionName string
}

type CreateAttributeOptionOutput struct {
	OptionId  uuid.UUID
	Name      string
	Ordering  int
	IsDefault bool
}

type CreateAttributeOutput struct {
	Id            uuid.UUID
	Name          string
	Options       []CreateAttributeOptionOutput
	DefaultOption CreateAttributeOptionOutput
}

type CreateAttributeCmd struct {
	attributeRepo AttributeRepo
}

func NewCreateAttributeGroupCmd(attributeRepo AttributeRepo) CreateAttributeCmd {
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
		DefaultOptionName: input.DefaultOptionName,
	})
	if err != nil {
		return CreateAttributeOutput{}, err
	}

	attribute, err = c.attributeRepo.InsertAttribute(ctx, attribute)
	if err != nil {
		return CreateAttributeOutput{}, err
	}

	defaultOption := attribute.DefaultOption()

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
		DefaultOption: CreateAttributeOptionOutput{
			OptionId:  defaultOption.Id().UUID(),
			Name:      defaultOption.Name().String(),
			Ordering:  defaultOption.Ordering(),
			IsDefault: defaultOption.IsDefault(),
		},
	}, nil
}
