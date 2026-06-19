package query

import (
	"context"
	"simpleforge/domain/player"
	"simpleforge/locallib/locallog"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type AttributeValuesRepo interface {
	GetAttributeValues(ctx context.Context, playerId player.PlayerId) ([]player.AttributeValue, error)
}

type GetAttributeValuesInput struct {
	PlayerId uuid.UUID
}

type GetAttributeValuesOutput struct {
	PlayerId        uuid.UUID
	AttributeValues []GetAttributeValueOutput
}

type GetAttributeValuesQuery struct {
	attributeValuesRepo AttributeValuesRepo
}

func NewGetAttributeValuesQuery(attributeValueRepo AttributeValuesRepo) GetAttributeValuesQuery {
	return GetAttributeValuesQuery{
		attributeValuesRepo: attributeValueRepo,
	}
}

func (q GetAttributeValuesQuery) Execute(ctx context.Context, input GetAttributeValuesInput) (GetAttributeValuesOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "get_attribute_values")
	logger.Info("get attribute values started")
	logger.Debug("input", locallog.StructKey, input)

	attributeValues, err := q.attributeValuesRepo.GetAttributeValues(ctx, player.PlayerId(input.PlayerId))
	if err != nil {
		return GetAttributeValuesOutput{}, err
	}

	output := GetAttributeValuesOutput{
		PlayerId: input.PlayerId,
		AttributeValues: localslice.Map(attributeValues, func(attributeValue player.AttributeValue) GetAttributeValueOutput {
			attribute := attributeValue.Attribute()
			return GetAttributeValueOutput{
				AttributeName:       attribute.Name().String(),
				AttributeOptionName: attributeValue.Option().Name().String(),
			}
		}),
	}

	logger.Info(
		"get attribute values completed",
		"player_id", output.PlayerId,
		"result_count", len(output.AttributeValues),
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
