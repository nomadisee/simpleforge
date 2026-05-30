package query

import (
	"context"
	"errors"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"

	"github.com/google/uuid"
)

type attributeGroupDb interface {
	GetAttributeGroups(ctx context.Context) ([]metric.AttributeDto, error)
	GetAttributeGroup(ctx context.Context, id uuid.UUID) (metric.AttributeDto, error)
	GetAttributeOptionsByAttributeId(ctx context.Context, id uuid.UUID) ([]metric.AttributeOptionDto, error)
	GetAttributes(ctx context.Context) (map[uuid.UUID][]metric.AttributeOptionDto, error)
}

type AttributeGroupQuery struct {
	attributeGroupDb attributeGroupDb
}

func NewAttributeGroupQuery(attributeGroupDb attributeGroupDb) AttributeGroupQuery {
	return AttributeGroupQuery{
		attributeGroupDb: attributeGroupDb,
	}
}

func (c AttributeGroupQuery) GetAttributeGroup(ctx context.Context, attributeGroupId metric.AttributeId) (metric.Attribute, error) {
	var attributeGroup metric.Attribute
	var err error

	err = localctx.WithinTx(ctx, func(ctx context.Context) error {
		attributeGroupDto, err := c.attributeGroupDb.GetAttributeGroup(ctx, attributeGroupId.UUID())
		if err != nil {
			return err
		}

		attributeDtos, err := c.attributeGroupDb.GetAttributeOptionsByAttributeId(ctx, attributeGroupDto.Id)
		if err != nil {
			return err
		}

		attributeGroupDto.Options = attributeDtos

		attributeGroup = metric.ReconstituteAttributeGroup(attributeGroupDto)

		return nil
	})

	return attributeGroup, err
}

func (c AttributeGroupQuery) GetAttributeGroups(ctx context.Context) ([]metric.Attribute, error) {
	attributeGroups := make([]metric.Attribute, 0)

	err := localctx.WithinTx(ctx, func(ctx context.Context) error {
		attributeGroupDtos, err := c.attributeGroupDb.GetAttributeGroups(ctx)
		if err != nil {
			return err
		}

		attributeDtosMap, err := c.attributeGroupDb.GetAttributes(ctx)
		if err != nil {
			return err
		}

		for _, attributeGroupDto := range attributeGroupDtos {
			attributeDtos, ok := attributeDtosMap[attributeGroupDto.Id]
			if !ok {
				return errors.New("attribute group attributes not found")
			}

			attributeGroupDto.Options = attributeDtos

			attributeGroups = append(attributeGroups, metric.ReconstituteAttributeGroup(attributeGroupDto))
		}

		return nil
	})

	return attributeGroups, err
}
