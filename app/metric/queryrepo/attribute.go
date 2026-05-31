package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localerr"

	"github.com/google/uuid"
)

type attributeDb interface {
	GetAttributes(ctx context.Context) ([]metric.AttributeDto, error)
	GetAttributeByName(ctx context.Context, name string) (metric.AttributeDto, error)
	GetAttributeOptionsByAttributeId(ctx context.Context, id uuid.UUID) ([]metric.AttributeOptionDto, error)
	GetAttributeOptions(ctx context.Context) (map[uuid.UUID][]metric.AttributeOptionDto, error)
}

type AttributeQuery struct {
	attributeDb attributeDb
}

func NewAttributeQuery(attributeDb attributeDb) AttributeQuery {
	return AttributeQuery{
		attributeDb: attributeDb,
	}
}

func (c AttributeQuery) GetAttributeByName(ctx context.Context, name generic.Name) (metric.Attribute, error) {
	var attribute metric.Attribute
	var err error

	err = localctx.WithinTx(ctx, func(ctx context.Context) error {
		attributeDto, err := c.attributeDb.GetAttributeByName(ctx, name.String())
		if err != nil {
			return err
		}

		attributeDtos, err := c.attributeDb.GetAttributeOptionsByAttributeId(ctx, attributeDto.Id)
		if err != nil {
			return err
		}

		attributeDto.Options = attributeDtos

		attribute = metric.ReconstituteAttribute(attributeDto)

		return nil
	})

	return attribute, err
}

func (c AttributeQuery) GetAttributes(ctx context.Context) ([]metric.Attribute, error) {
	attributes := make([]metric.Attribute, 0)

	err := localctx.WithinTx(ctx, func(ctx context.Context) error {
		attributeDtos, err := c.attributeDb.GetAttributes(ctx)
		if err != nil {
			return err
		}

		optionDtosMap, err := c.attributeDb.GetAttributeOptions(ctx)
		if err != nil {
			return err
		}

		for _, attributeDto := range attributeDtos {
			optionDtos, ok := optionDtosMap[attributeDto.Id]
			if !ok {
				return localerr.NotFoundf("attribute options not found for attribute %q", attributeDto.Name)
			}

			attributeDto.Options = optionDtos

			attributes = append(attributes, metric.ReconstituteAttribute(attributeDto))
		}

		return nil
	})

	return attributes, err
}
