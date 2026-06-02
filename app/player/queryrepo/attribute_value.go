package queryrepo

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"

	"github.com/google/uuid"
)

type attributeValueDb interface {
	GetAttributeValue(ctx context.Context, playerId uuid.UUID, attributeId uuid.UUID) (player.AttributeValueDto, error)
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
