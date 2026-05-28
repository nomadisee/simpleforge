package cmd

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type GroupRepo interface {
	InsertGroup(ctx context.Context, group metric.AttributeGroup) (metric.AttributeGroup, error)
}

type CreateAttributeInput struct {
	Name string
}

type CreateAttributeGroupInput struct {
	Name       string
	Attributes []CreateAttributeInput
}

type CreateAttributeOutput struct {
	AttributeId uuid.UUID
	Name        string
}

type CreateAttributeGroupOutput struct {
	GroupId    uuid.UUID
	Name       string
	Attributes []CreateAttributeOutput
}

type GroupCmd struct {
	groupRepo GroupRepo
}

func NewCreateAttributeGroupCmd(groupRepo GroupRepo) GroupCmd {
	return GroupCmd{
		groupRepo: groupRepo,
	}
}

func (c GroupCmd) Execute(ctx context.Context, input CreateAttributeGroupInput) (CreateAttributeGroupOutput, error) {
	group, err := metric.NewGroup(metric.AttributeGroupDto{
		Name: input.Name,
		Attributes: localslice.Map(input.Attributes, func(a CreateAttributeInput) metric.AttributeDto {
			return metric.AttributeDto{
				Name: a.Name,
			}
		}),
	})
	if err != nil {
		return CreateAttributeGroupOutput{}, err
	}

	group, err = c.groupRepo.InsertGroup(ctx, group)
	if err != nil {
		return CreateAttributeGroupOutput{}, err
	}

	return CreateAttributeGroupOutput{
		GroupId: group.Id().UUID(),
		Name:    group.Name().String(),
		Attributes: localslice.Map(
			group.Attributes(),
			func(attribute metric.Attribute) CreateAttributeOutput {
				return CreateAttributeOutput{
					AttributeId: attribute.Id().UUID(),
					Name:        attribute.Name().String(),
				}
			},
		),
	}, nil
}
