package query

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"

	"github.com/google/uuid"
)

type attributeGroupDb interface {
	GetAttributeGroup(ctx context.Context, id uuid.UUID) (metric.AttributeGroupDto, error)
	GetAttributes(ctx context.Context, id uuid.UUID) ([]metric.AttributeDto, error)
}

type GroupQuery struct {
	attributeGroupDb attributeGroupDb
}

func NewGroupQuery(attributeGroupDb attributeGroupDb) GroupQuery {
	return GroupQuery{
		attributeGroupDb: attributeGroupDb,
	}
}

func (c GroupQuery) GetAttributeGroup(ctx context.Context, attributeGroupId metric.GroupId) (metric.AttributeGroup, error) {
	var group metric.AttributeGroup
	var err error

	err = localctx.WithinTx(ctx, func(ctx context.Context) error {
		groupDto, err := c.attributeGroupDb.GetAttributeGroup(ctx, attributeGroupId.UUID())
		if err != nil {
			return err
		}

		attributeDtos, err := c.attributeGroupDb.GetAttributes(ctx, groupDto.Id)
		if err != nil {
			return err
		}

		groupDto.Attributes = attributeDtos

		group = metric.ReconstituteAttributeGroup(groupDto)

		return nil
	})

	return group, err
}

func (c GroupQuery) GetGroups(ctx context.Context) (map[metric.GroupId]metric.AttributeGroup, error) {
	if groups, ok, err := c.groupCache.GetGroups(ctx); ok {
		return groups, nil
	} else if err != nil {
		return nil, err
	}

	return nil, nil
}
