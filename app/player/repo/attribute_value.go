package repo

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/locallog"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type attributeValueDb interface {
	GetAttributeValue(ctx context.Context, playerId uuid.UUID, attributeId uuid.UUID) (player.AttributeValueDto, error)
	GetAttributeValues(ctx context.Context, playerId uuid.UUID) ([]player.AttributeValueDto, error)
	UpsertAttributeValue(ctx context.Context, attributeValue player.AttributeValueDto) error
	DeleteAttributeValue(ctx context.Context, playerId uuid.UUID, attributeName string) (uuid.UUID, string, error)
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
	logger := locallog.AppLogger(ctx, domain, "get_attribute_value")

	dto, err := c.attributeValueDb.GetAttributeValue(ctx, playerId.UUID(), attributeId.UUID())
	if err != nil {
		if localerr.IsNoRows(err) || localerr.Is(err, localerr.KindNotFound) {
			logger.Warn("failed to get attribute value because attribute value was not found", "player_id", playerId.UUID(), "attribute_id", attributeId.UUID(), locallog.ErrorKey, err)
		} else {
			logger.Error("failed to get attribute value", "player_id", playerId.UUID(), "attribute_id", attributeId.UUID(), locallog.ErrorKey, err)
		}
		return player.AttributeValue{}, err
	}

	return player.ReconstituteAttributeValue(dto), nil
}

func (c AttributeValueRepo) GetAttributeValues(
	ctx context.Context,
	playerId player.PlayerId,
) ([]player.AttributeValue, error) {
	logger := locallog.AppLogger(ctx, domain, "get_attribute_values")

	dtos, err := c.attributeValueDb.GetAttributeValues(ctx, playerId.UUID())
	if err != nil {
		logger.Error("failed to get attribute values", locallog.ErrorKey, err)
		return nil, err
	}

	return localslice.Map(dtos, player.ReconstituteAttributeValue), nil
}

func (r AttributeValueRepo) UpsertAttributeValue(ctx context.Context, attributeValue player.AttributeValue) (player.AttributeValue, error) {
	logger := locallog.AppLogger(ctx, domain, "upsert_attribute_value")

	err := r.attributeValueDb.UpsertAttributeValue(ctx, attributeValue.Dto())
	if localerr.IsUniqueViolation(err) {
		logger.Warn("upsert attribute value rejected by unique constraint", locallog.ErrorKey, err)
		return player.AttributeValue{}, localerr.Conflict("player already has a value for this attribute", "delete the existing value and try again")
	}
	if err != nil {
		logger.Error("failed to upsert attribute value", locallog.ErrorKey, err)
		return player.AttributeValue{}, err
	}

	return attributeValue, nil
}

func (r AttributeValueRepo) InsertAttributeValue(ctx context.Context, attributeValue player.AttributeValue) (player.AttributeValue, error) {
	return r.UpsertAttributeValue(ctx, attributeValue)
}

func (r AttributeValueRepo) DeleteAttributeValue(
	ctx context.Context,
	playerId player.PlayerId,
	attributeName generic.Name,
) (player.PlayerId, generic.Name, error) {
	logger := locallog.AppLogger(ctx, domain, "delete_attribute_value")

	deletedPlayerId, deletedAttributeName, err := r.attributeValueDb.DeleteAttributeValue(
		ctx,
		playerId.UUID(),
		attributeName.String(),
	)
	if err != nil {
		if localerr.IsNoRows(err) || localerr.Is(err, localerr.KindNotFound) {
			logger.Warn("failed to delete attribute value because attribute value was not found", "player_id", playerId.UUID(), "attribute_name", attributeName.String(), locallog.ErrorKey, err)
		} else {
			logger.Error("failed to delete attribute value", "player_id", playerId.UUID(), "attribute_name", attributeName.String(), locallog.ErrorKey, err)
		}
		return player.PlayerId{}, "", err
	}

	return player.PlayerId(deletedPlayerId), generic.Name(deletedAttributeName), nil
}
