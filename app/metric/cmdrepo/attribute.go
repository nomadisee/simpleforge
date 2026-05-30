package cmdrepo

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"

	"github.com/google/uuid"
)

type AttributeGroupDb interface {
	InsertAttribute(ctx context.Context, attributeGroup metric.Attribute) (uuid.UUID, error)
	InsertAttributeOptions(ctx context.Context, attributeId metric.AttributeId, options []metric.AttributeOption) ([]metric.AttributeOptionDto, error)
}

type AttributeGroupRepo struct {
	attributeGroupDb AttributeGroupDb
}

func NewAttributeGroupRepo(attributeGroupDb AttributeGroupDb) AttributeGroupRepo {
	return AttributeGroupRepo{
		attributeGroupDb: attributeGroupDb,
	}
}

func (r AttributeGroupRepo) InsertAttribute(ctx context.Context, attribute metric.Attribute) (metric.Attribute, error) {
	var newAttributeGroup metric.Attribute

	err := localctx.WithinTx(ctx, func(ctx context.Context) error {
		uuid, err := r.attributeGroupDb.InsertAttribute(ctx, attribute)
		if err != nil {
			return err
		}

		attributeGroupDto := attribute.Dto()
		attributeGroupDto.Id = uuid

		attributeDtos, err := r.attributeGroupDb.InsertAttributeOptions(ctx, attribute.Id(), attribute.Options())
		if err != nil {
			return err
		}

		attributeGroupDto.Options = attributeDtos

		newAttributeGroup = metric.ReconstituteAttributeGroup(attributeGroupDto)

		return nil
	})
	if err != nil {
		return metric.Attribute{}, err
	}

	return newAttributeGroup, nil
}
