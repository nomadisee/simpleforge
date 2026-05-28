package cmdrepo

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"

	"github.com/google/uuid"
)

type AttributeGroupDb interface {
	InsertAttributeGroup(ctx context.Context, attributeGroup metric.AttributeGroup) (uuid.UUID, error)
	InsertAttributes(ctx context.Context, attributes []metric.Attribute) ([]metric.AttributeDto, error)
	InsertAttributeGroupAttributeRelations(ctx context.Context, attributeGroup metric.AttributeGroup) error
}

type GroupRepo struct {
	attributeGroupDb AttributeGroupDb
}

func NewGroupRepo(attributeGroupDb AttributeGroupDb) GroupRepo {
	return GroupRepo{
		attributeGroupDb: attributeGroupDb,
	}
}

func (r GroupRepo) InsertGroup(ctx context.Context, attributeGroup metric.AttributeGroup) (metric.AttributeGroup, error) {
	err := localctx.WithinTx(ctx, func(ctx context.Context) error {
		uuid, err := r.attributeGroupDb.InsertAttributeGroup(ctx, attributeGroup)
		if err != nil {
			return err
		}

		attributeGroup.SetId(uuid)

		attributeDtos, err := r.attributeGroupDb.InsertAttributes(ctx, attributeGroup.Attributes())
		if err != nil {
			return err
		}

		var attributes []metric.Attribute
		for _, dto := range attributeDtos {
			attributes = append(attributes, metric.ReconstituteAttribute(dto, &attributeGroup))
		}

		err = attributeGroup.SetAttributes(attributes)
		if err != nil {
			return err
		}

		err = r.attributeGroupDb.InsertAttributeGroupAttributeRelations(ctx, attributeGroup)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return metric.AttributeGroup{}, err
	}

	return attributeGroup, nil
}
