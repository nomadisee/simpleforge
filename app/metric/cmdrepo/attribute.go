package cmdrepo

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"
)

type AttributeDb interface {
	InsertAttributeWithOptions(ctx context.Context, attribute metric.Attribute) error
}

type AttributeRepo struct {
	attributeDb AttributeDb
}

func NewAttributeRepo(attributeDb AttributeDb) AttributeRepo {
	return AttributeRepo{
		attributeDb: attributeDb,
	}
}

func (r AttributeRepo) InsertAttribute(ctx context.Context, attribute metric.Attribute) (metric.Attribute, error) {
	err := localctx.WithinTx(ctx, func(ctx context.Context) error {
		if err := r.attributeDb.InsertAttributeWithOptions(ctx, attribute); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return metric.Attribute{}, err
	}

	return attribute, nil
}
