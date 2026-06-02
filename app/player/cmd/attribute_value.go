package cmd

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
	InsertAttributeValue(ctx context.Context, attributeValue player.AttributeValue) (player.AttributeValue, error)
}

type CreateAttributeValueInput struct {
	PlayerId      uuid.UUID
	AttributeName string
	OptionName    string
}

type CreateAttributeValueOutput struct {
	PlayerId      uuid.UUID
	AttributeName string
	OptionName    string
}

type CreateAttributeValueCmd struct {
	attributeRepo      AttributeRepo
	attributeValueRepo AttributeValueRepo
}

func NewCreateAttributeValueCmd(attributeRepo AttributeRepo, attributeValueRepo AttributeValueRepo) CreateAttributeValueCmd {
	return CreateAttributeValueCmd{
		attributeRepo:      attributeRepo,
		attributeValueRepo: attributeValueRepo,
	}
}

func (c CreateAttributeValueCmd) Execute(ctx context.Context, input CreateAttributeValueInput) (CreateAttributeValueOutput, error) {
	var attributeValue player.AttributeValue
	var option metric.AttributeOption
	var ok bool

	err := localctx.WithinTx(ctx, func(ctx context.Context) error {
		attribute, err := c.attributeRepo.GetAttributeByName(ctx, generic.Name(input.AttributeName))
		if err != nil {
			return err
		}

		option, ok = attribute.GetOptionByName(generic.Name(input.OptionName))
		if !ok {
			return localerr.NotFoundf(
				"attribute option %q does not exist on attribute %q",
				input.OptionName,
				input.AttributeName,
			)
		}

		attributeValue, err = player.NewAttributeValue(player.NewAttributeValueDto{
			PlayerId:  input.PlayerId,
			Attribute: attribute,
			Option:    option,
		})
		if err != nil {
			return err
		}

		attributeValue, err = c.attributeValueRepo.InsertAttributeValue(ctx, attributeValue)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return CreateAttributeValueOutput{}, err
	}

	attribute := attributeValue.Attribute()
	return CreateAttributeValueOutput{
		PlayerId:      attributeValue.PlayerId().UUID(),
		AttributeName: attribute.Name().String(),
		OptionName:    option.Name().String(),
	}, nil
}
