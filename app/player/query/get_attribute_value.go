package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localerr"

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
	var attributeValue player.AttributeValue
	var option metric.AttributeOption
	var ok bool

	err := localctx.WithinTx(ctx, func(ctx context.Context) error {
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
			return localerr.NotFoundf("player does not have a value for attribute %q", input.AttributeName)
		}

		return nil
	})
	if err != nil {
		return GetAttributeValueOutput{}, err
	}

	attribute := attributeValue.Attribute()
	return GetAttributeValueOutput{
		PlayerId:            input.PlayerId,
		AttributeName:       attribute.Name().String(),
		AttributeOptionName: option.Name().String(),
	}, nil
}
