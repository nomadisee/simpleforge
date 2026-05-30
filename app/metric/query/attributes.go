package query

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"
)

type AttributeGroupsRepo interface {
	GetAttributeGroups(ctx context.Context) ([]metric.Attribute, error)
}

type GetAttributeGroupsOutput struct {
	AttributeGroups []GetAttributeGroupOutput
}

type AttributeGroupsQuery struct {
	attributeGroupsRepo AttributeGroupsRepo
}

func NewAttributeGroupsQuery(attributeGroupsRepo AttributeGroupsRepo) AttributeGroupsQuery {
	return AttributeGroupsQuery{
		attributeGroupsRepo: attributeGroupsRepo,
	}
}

func (c AttributeGroupsQuery) Execute(ctx context.Context) (GetAttributeGroupsOutput, error) {
	attributeGroups, err := c.attributeGroupsRepo.GetAttributeGroups(ctx)
	if err != nil {
		return GetAttributeGroupsOutput{}, err
	}

	return GetAttributeGroupsOutput{
		AttributeGroups: localslice.Map(attributeGroups, c.AttributeGroupToGetAttributeGroupOutput),
	}, nil
}

func (c AttributeGroupsQuery) AttributeGroupToGetAttributeGroupOutput(attributeGroup metric.Attribute) GetAttributeGroupOutput {
	return GetAttributeGroupOutput{
		Id:   attributeGroup.Id().UUID(),
		Name: attributeGroup.Name().String(),
		Attributes: localslice.Map(
			attributeGroup.Options(),
			func(a metric.AttributeOption) GetAttributeOutput {
				return GetAttributeOutput{
					Id:   a.Id().UUID(),
					Name: a.Name().String(),
				}
			},
		),
	}
}
