package repo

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
	UpsertAttributeWithOptions(ctx context.Context, attribute metric.AttributeDto) (metric.AttributeDto, error)
	DeleteAttribute(ctx context.Context, name string) (uuid.UUID, error)
}

type AttributeRepo struct {
	attributeDb attributeDb
}

func NewAttributeRepo(attributeDb attributeDb) AttributeRepo {
	return AttributeRepo{
		attributeDb: attributeDb,
	}
}

func (c AttributeRepo) GetAttributeByName(ctx context.Context, name generic.Name) (metric.Attribute, error) {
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

func (c AttributeRepo) GetAttributes(ctx context.Context) ([]metric.Attribute, error) {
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

func (r AttributeRepo) UpsertAttribute(ctx context.Context, attribute metric.Attribute) (metric.Attribute, error) {
	var upserted metric.Attribute

	err := localctx.WithinTx(
		ctx,
		func(ctx context.Context) error {
			dto, err := r.attributeDb.UpsertAttributeWithOptions(ctx, attribute.Dto())
			if localerr.IsUniqueViolation(err) {
				return localerr.Conflictf("attribute %q could not be upserted due to a uniqueness conflict", "inspect attribute name", attribute.Name())
			}
			if err != nil {
				return err
			}

			upserted = metric.ReconstituteAttribute(dto)

			return nil
		},
	)
	if err != nil {
		return metric.Attribute{}, err
	}

	return upserted, nil
}

func (d AttributeRepo) DeleteAttribute(ctx context.Context, name generic.Name) (metric.AttributeId, error) {
	id, err := d.attributeDb.DeleteAttribute(ctx, name.String())
	if err != nil {
		return metric.AttributeId{}, err
	}

	return metric.AttributeId(id), nil
}
