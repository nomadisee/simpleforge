package cmd

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/locallog"

	"github.com/google/uuid"
)

type AttributeRepo interface {
	GetAttributeByName(ctx context.Context, name generic.Name) (metric.Attribute, error)
}

type AttributeValueRepo interface {
	UpsertAttributeValue(ctx context.Context, attributeValue player.AttributeValue) (player.AttributeValue, error)
}

type UpsertAttributeValueInput struct {
	PlayerId      uuid.UUID
	AttributeName string
	OptionName    string
}

type UpsertAttributeValueOutput struct {
	PlayerId      uuid.UUID
	AttributeName string
	OptionName    string
}

type UpsertAttributeValueCmd struct {
	attributeRepo      AttributeRepo
	attributeValueRepo AttributeValueRepo
}

func NewUpsertAttributeValueCmd(attributeRepo AttributeRepo, attributeValueRepo AttributeValueRepo) UpsertAttributeValueCmd {
	return UpsertAttributeValueCmd{
		attributeRepo:      attributeRepo,
		attributeValueRepo: attributeValueRepo,
	}
}

func (c UpsertAttributeValueCmd) Execute(ctx context.Context, input UpsertAttributeValueInput) (UpsertAttributeValueOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "upsert_attribute_value")
	logger.Info("upsert attribute value started")
	logger.Debug("input", locallog.StructKey, input)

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

		attributeValue, err = c.attributeValueRepo.UpsertAttributeValue(ctx, attributeValue)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return UpsertAttributeValueOutput{}, err
	}

	attribute := attributeValue.Attribute()
	output := UpsertAttributeValueOutput{
		PlayerId:      attributeValue.PlayerId().UUID(),
		AttributeName: attribute.Name().String(),
		OptionName:    option.Name().String(),
	}

	logger.Info(
		"upsert attribute value completed",
		"player_id", output.PlayerId,
		"attribute_name", output.AttributeName,
		"option_name", output.OptionName,
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
