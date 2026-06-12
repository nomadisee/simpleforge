package queryrepo

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type attributeValueDb interface {
	GetAttributeValue(ctx context.Context, playerId uuid.UUID, attributeId uuid.UUID) (player.AttributeValueDto, error)
	GetAttributeValues(ctx context.Context, playerId uuid.UUID) ([]player.AttributeValueDto, error)
}

type AttributeValueRepo struct {
	attributeValueDb attributeValueDb
}

func NewAttributeValueQueryRepo(attributeValueDb attributeValueDb) AttributeValueRepo {
	return AttributeValueRepo{
		attributeValueDb: attributeValueDb,
	}
}

func (c AttributeValueRepo) GetAttributeValue(
	ctx context.Context,
	playerId player.PlayerId,
	attributeId metric.AttributeId,
) (player.AttributeValue, error) {
	dto, err := c.attributeValueDb.GetAttributeValue(ctx, playerId.UUID(), attributeId.UUID())
	if err != nil {
		return player.AttributeValue{}, err
	}

	return player.ReconstituteAttributeValue(dto), nil
}

func (c AttributeValueRepo) GetAttributeValues(
	ctx context.Context,
	playerId player.PlayerId,
) ([]player.AttributeValue, error) {
	dtos, err := c.attributeValueDb.GetAttributeValues(ctx, playerId.UUID())
	if err != nil {
		return nil, err
	}

	return localslice.Map(dtos, player.ReconstituteAttributeValue), nil
}
