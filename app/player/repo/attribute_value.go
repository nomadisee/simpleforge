package repo

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type attributeValueDb interface {
	GetAttributeValue(ctx context.Context, playerId uuid.UUID, attributeId uuid.UUID) (player.AttributeValueDto, error)
	GetAttributeValues(ctx context.Context, playerId uuid.UUID) ([]player.AttributeValueDto, error)
	InsertAttributeValue(ctx context.Context, attributeValue player.AttributeValueDto) error
}

type AttributeValueRepo struct {
	attributeValueDb attributeValueDb
}

func NewAttributeValueRepo(attributeValueDb attributeValueDb) AttributeValueRepo {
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
