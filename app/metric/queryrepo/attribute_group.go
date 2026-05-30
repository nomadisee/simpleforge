package query

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"

	"github.com/google/uuid"
)

type attributeGroupDb interface {
	GetAttributeGroups(ctx context.Context) (metric.AttributeGroupDto, error)
	GetAttributeGroup(ctx context.Context, id uuid.UUID) (metric.AttributeGroupDto, error)
	GetAttributes(ctx context.Context, id uuid.UUID) ([]metric.AttributeDto, error)
}

type AttributeGroupQuery struct {
	attributeGroupDb attributeGroupDb
}

func NewAttributeGroupQuery(attributeGroupDb attributeGroupDb) AttributeGroupQuery {
	return AttributeGroupQuery{
		attributeGroupDb: attributeGroupDb,
	}
}

func (c AttributeGroupQuery) GetAttributeGroups(ctx context.Context) (metric.AttributeGroup, error) {
	var attributeGroup metric.AttributeGroup
	var err error

	err = localctx.WithinTx(ctx, func(ctx context.Context) error {
		attributeGroupDto, err := c.attributeGroupDb.GetAttributeGroups(ctx)
		if err != nil {
			return err
		}

		attributeDtos, err := c.attributeGroupDb.GetAttributes(ctx, attributeGroupDto.Id)
		if err != nil {
			return err
		}

		attributeGroupDto.Attributes = attributeDtos

		attributeGroup = metric.ReconstituteAttributeGroup(attributeGroupDto)

		return nil
	})

	return attributeGroup, err
}

func (c AttributeGroupQuery) GetAttributeGroup(ctx context.Context, attributeGroupId metric.AttributeGroupId) (metric.AttributeGroup, error) {
	var attributeGroup metric.AttributeGroup
	var err error

	err = localctx.WithinTx(ctx, func(ctx context.Context) error {
		attributeGroupDto, err := c.attributeGroupDb.GetAttributeGroup(ctx, attributeGroupId.UUID())
		if err != nil {
			return err
		}

		attributeDtos, err := c.attributeGroupDb.GetAttributes(ctx, attributeGroupDto.Id)
		if err != nil {
			return err
		}

		attributeGroupDto.Attributes = attributeDtos

		attributeGroup = metric.ReconstituteAttributeGroup(attributeGroupDto)

		return nil
	})

	return attributeGroup, err
}

func (c AttributeGroupQuery) GetGroups(ctx context.Context) (map[metric.AttributeGroupId]metric.AttributeGroup, error) {
	return nil, nil
}
