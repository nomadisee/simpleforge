package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"
	"simpleforge/locallib/lctx"
	"simpleforge/locallib/lerr"
	"simpleforge/locallib/llog"

	"github.com/google/uuid"
)

type AttributeRepo interface {
	GetAttributeByName(ctx context.Context, name generic.Name) (metric.Attribute, error)
}

type AttributeValueRepo interface {
	GetAttributeValue(ctx context.Context, playerId player.PlayerId, attributeId metric.AttributeId) (player.AttributeValue, error)
}

type GetAttributeValueInput struct {
	PlayerId      uuid.UUID
	AttributeName string
}

type GetAttributeValueOutput struct {
	PlayerId            uuid.UUID
	AttributeName       string
	AttributeOptionName string
}

type GetAttributeValueQuery struct {
	attributeRepo      AttributeRepo
	attributeValueRepo AttributeValueRepo
}

func NewGetAttributeValueQuery(attributeRepo AttributeRepo, attributeValueRepo AttributeValueRepo) GetAttributeValueQuery {
	return GetAttributeValueQuery{
		attributeRepo:      attributeRepo,
		attributeValueRepo: attributeValueRepo,
	}
}

func (q GetAttributeValueQuery) Execute(ctx context.Context, input GetAttributeValueInput) (GetAttributeValueOutput, error) {
	logger := llog.AppLogger(ctx, domain, "get_attribute_value")
	logger.Info("get attribute value started")
	logger.Debug("input", llog.StructKey, input)

	var attributeValue player.AttributeValue
	var option metric.AttributeOption
	var ok bool

	err := lctx.WithinTx(ctx, func(ctx context.Context) error {
		attribute, err := q.attributeRepo.GetAttributeByName(ctx, generic.Name(input.AttributeName))
		if err != nil {
			return err
		}

		attributeValue, err = q.attributeValueRepo.GetAttributeValue(ctx, player.PlayerId(input.PlayerId), attribute.Id())
		if err != nil {
			return err
		}

		option, ok = attribute.GetOptionById(attributeValue.Option().Id())
		if !ok {
			return lerr.NotFoundf(
				"player does not have value for attribute",
				"ensure attribute option %q exists on attribute %q",
				option.Name().String(),
				attribute.Name().String(),
			)
		}

		return nil
	})
	if err != nil {
		return GetAttributeValueOutput{}, err
	}

	attribute := attributeValue.Attribute()
	output := GetAttributeValueOutput{
		PlayerId:            input.PlayerId,
		AttributeName:       attribute.Name().String(),
		AttributeOptionName: option.Name().String(),
	}

	logger.Info(
		"get attribute value completed",
		"player_id", output.PlayerId,
		"attribute_name", output.AttributeName,
		"option_name", output.AttributeOptionName,
		llog.DurationMsKey, llog.RequestDurationMs(ctx),
	)
	logger.Debug("output", llog.StructKey, output)

	return output, nil
}
