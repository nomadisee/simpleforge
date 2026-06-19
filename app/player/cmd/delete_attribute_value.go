package cmd

import (
	"context"
	"simpleforge/domain/generic"
	player_domain "simpleforge/domain/player"
	"simpleforge/locallib/locallog"

	"github.com/google/uuid"
)

type DeleteAttributeValueRepo interface {
	DeleteAttributeValue(
		ctx context.Context,
		playerId player_domain.PlayerId,
		attributeName generic.Name,
	) (player_domain.PlayerId, generic.Name, error)
}

type DeleteAttributeValueInput struct {
	PlayerId      uuid.UUID
	AttributeName string
}

type DeleteAttributeValueOutput struct {
	PlayerId      uuid.UUID
	AttributeName string
}

type DeleteAttributeValueCmd struct {
	deleteAttributeValueRepo DeleteAttributeValueRepo
}

func NewDeleteAttributeValueCmd(deleteAttributeValueRepo DeleteAttributeValueRepo) DeleteAttributeValueCmd {
	return DeleteAttributeValueCmd{
		deleteAttributeValueRepo: deleteAttributeValueRepo,
	}
}

func (c DeleteAttributeValueCmd) Execute(
	ctx context.Context,
	input DeleteAttributeValueInput,
) (DeleteAttributeValueOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "delete_attribute_value")
	logger.Info("delete attribute value started")
	logger.Debug("input", locallog.StructKey, input)

	playerId, attributeName, err := c.deleteAttributeValueRepo.DeleteAttributeValue(
		ctx,
		player_domain.PlayerId(input.PlayerId),
		generic.Name(input.AttributeName),
	)
	if err != nil {
		return DeleteAttributeValueOutput{}, err
	}

	output := DeleteAttributeValueOutput{
		PlayerId:      playerId.UUID(),
		AttributeName: attributeName.String(),
	}

	logger.Info(
		"delete attribute value completed",
		"player_id", output.PlayerId,
		"attribute_name", output.AttributeName,
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
