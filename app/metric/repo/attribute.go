package repo

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/lctx"
	"simpleforge/locallib/lerr"
	"simpleforge/locallib/llog"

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
	logger := llog.AppLogger(ctx, domain, "get_attribute_by_name")

	var attribute metric.Attribute
	var err error

	err = lctx.WithinTx(ctx, func(ctx context.Context) error {
		attributeDto, err := c.attributeDb.GetAttributeByName(ctx, name.String())
		if err != nil {
			if lerr.IsNotFound(err) {
				logger.Warn("failed to get attribute by name because attribute was not found", "attribute_name", name.String(), llog.ErrorKey, err)
				return lerr.NotFoundf("attribute not found", "ensure attribute %q is correct", name.String())
			}
			logger.Error("failed to get attribute by name", "attribute_name", name.String(), llog.ErrorKey, err)
			return err
		}

		attributeDtos, err := c.attributeDb.GetAttributeOptionsByAttributeId(ctx, attributeDto.Id)
		if err != nil {
			logger.Error("failed to get attribute by name", llog.ErrorKey, err)
			return err
		}

		attributeDto.Options = attributeDtos

		attribute = metric.ReconstituteAttribute(attributeDto)

		return nil
	})

	return attribute, err
}

func (c AttributeRepo) GetAttributes(ctx context.Context) ([]metric.Attribute, error) {
	logger := llog.AppLogger(ctx, domain, "get_attributes")

	attributes := make([]metric.Attribute, 0)

	err := lctx.WithinTx(ctx, func(ctx context.Context) error {
		attributeDtos, err := c.attributeDb.GetAttributes(ctx)
		if err != nil {
			if lerr.IsNoRows(err) {
				logger.Warn("failed to get attributes because no attributes were found", llog.ErrorKey, err)
			}
			logger.Error("failed to get attributes", llog.ErrorKey, err)
			return err
		}

		optionDtosMap, err := c.attributeDb.GetAttributeOptions(ctx)
		if err != nil {
			logger.Error("failed to get attribute options while attributes exist", llog.ErrorKey, err)
			if lerr.IsNoRows(err) {
				return lerr.NotFoundf("attribute options not found", "options not found though %q attributes exist - contact support", len(attributeDtos))
			}
			return err
		}

		for _, attributeDto := range attributeDtos {
			optionDtos, ok := optionDtosMap[attributeDto.Id]
			if !ok {
				return lerr.NotFoundf("attribute options not found", "ensure attribute option %q is correct", attributeDto.Name)
			}

			attributeDto.Options = optionDtos

			attributes = append(attributes, metric.ReconstituteAttribute(attributeDto))
		}

		return nil
	})

	return attributes, err
}

func (r AttributeRepo) UpsertAttribute(ctx context.Context, attribute metric.Attribute) (metric.Attribute, error) {
	logger := llog.AppLogger(ctx, domain, "upsert_attribute")

	var upserted metric.Attribute

	err := lctx.WithinTx(
		ctx,
		func(ctx context.Context) error {
			dto, err := r.attributeDb.UpsertAttributeWithOptions(ctx, attribute.Dto())
			if lerr.IsUniqueViolation(err) {
				logger.Warn("upsert attribute rejected by unique constraint", llog.ErrorKey, err)
				return lerr.Conflictf("attribute %q could not be upserted due to a uniqueness conflict", "inspect attribute name", attribute.Name())
			}
			if err != nil {
				logger.Error("failed to upsert attribute", llog.ErrorKey, err)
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
	logger := llog.AppLogger(ctx, domain, "delete_attribute")

	id, err := d.attributeDb.DeleteAttribute(ctx, name.String())
	if err != nil {
		if lerr.IsNoRows(err) || lerr.Is(err, lerr.KindNotFound) {
			logger.Warn("failed to delete attribute because attribute was not found", "attribute_name", name.String(), llog.ErrorKey, err)
		} else {
			logger.Error("failed to delete attribute", "attribute_name", name.String(), llog.ErrorKey, err)
		}
		return metric.AttributeId{}, err
	}

	return metric.AttributeId(id), nil
}
