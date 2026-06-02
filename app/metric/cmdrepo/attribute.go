package cmdrepo

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localerr"
)

type AttributeDb interface {
	InsertAttributeWithOptions(ctx context.Context, attribute metric.AttributeDto) error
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
	err := localctx.WithinTx(
		ctx,
		func(ctx context.Context) error {
			err := r.attributeDb.InsertAttributeWithOptions(ctx, attribute.Dto())
			if localerr.IsUniqueViolation(err) {
				return localerr.Conflictf("attribute name %q has already been used", attribute.Name())
			}
			if err != nil {
				return err
			}

			return nil
		},
	)
	if err != nil {
		return metric.Attribute{}, err
	}

	return attribute, nil
}
