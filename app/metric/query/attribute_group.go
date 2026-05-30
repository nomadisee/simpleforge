package query

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type AttributeGroupRepo interface {
	GetAttributeGroup(ctx context.Context, id metric.AttributeGroupId) (metric.AttributeGroup, error)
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

type AttributeGroupQuery struct {
	attributeGroupRepo AttributeGroupRepo
}

func NewAttributeGroupQuery(attributeGroupRepo AttributeGroupRepo) AttributeGroupQuery {
	return AttributeGroupQuery{
		attributeGroupRepo: attributeGroupRepo,
	}
}

func (c AttributeGroupQuery) Execute(ctx context.Context, input GetAttributeGroupInput) (GetAttributeGroupOutput, error) {
	attributeGroup, err := c.attributeGroupRepo.GetAttributeGroup(ctx, metric.AttributeGroupId(input.Id))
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
