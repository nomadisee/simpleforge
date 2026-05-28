package query

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type GroupRepo interface {
	GetAttributeGroup(ctx context.Context, id metric.GroupId) (metric.AttributeGroup, error)
}

type GetAttributeGroupInput struct {
	Id uuid.UUID
}

type GetAttributeOutput struct {
	Id   uuid.UUID
	Name string
}

type GetAttributeGroupOutput struct {
	Id         uuid.UUID
	Name       string
	Attributes []GetAttributeOutput
}

type GroupQuery struct {
	groupRepo GroupRepo
}

func NewGroupQuery(groupRepo GroupRepo) GroupQuery {
	return GroupQuery{
		groupRepo: groupRepo,
	}
}

func (c GroupQuery) Execute(ctx context.Context, input GetAttributeGroupInput) (GetAttributeGroupOutput, error) {
	attributeGroup, err := c.groupRepo.GetAttributeGroup(ctx, metric.GroupId(input.Id))
	if err != nil {
		return GetAttributeGroupOutput{}, err
	}

	return GetAttributeGroupOutput{
		Id:   attributeGroup.Id().UUID(),
		Name: attributeGroup.Name().String(),
		Attributes: localslice.Map(
			attributeGroup.Attributes(),
			func(a metric.Attribute) GetAttributeOutput {
				return GetAttributeOutput{
					Id:   a.Id().UUID(),
					Name: a.Name().String(),
				}
			},
		),
	}, nil
}
