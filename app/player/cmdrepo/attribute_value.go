package cmdrepo

import (
	"context"
	"simpleforge/domain/player"
	"simpleforge/locallib/localerr"
)

type AttributeValueDb interface {
	InsertAttributeValue(ctx context.Context, attributeValue player.AttributeValueDto) error
}

type AttributeValueRepo struct {
	attributeValueDb AttributeValueDb
}

func NewAttributeValueCommandRepo(attributeValueDb AttributeValueDb) AttributeValueRepo {
	return AttributeValueRepo{
		attributeValueDb: attributeValueDb,
	}
}

func (r AttributeValueRepo) InsertAttributeValue(ctx context.Context, attributeValue player.AttributeValue) (player.AttributeValue, error) {
	err := r.attributeValueDb.InsertAttributeValue(ctx, attributeValue.Dto())
	if localerr.IsUniqueViolation(err) {
		return player.AttributeValue{}, localerr.Conflict("player already has a value for this attribute")
	}
	if err != nil {
		return player.AttributeValue{}, err
	}

	return attributeValue, nil
}
