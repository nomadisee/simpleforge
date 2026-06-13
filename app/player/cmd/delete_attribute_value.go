package cmd

import (
	"context"
	"simpleforge/domain/generic"
	player_domain "simpleforge/domain/player"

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
	playerId, attributeName, err := c.deleteAttributeValueRepo.DeleteAttributeValue(
		ctx,
		player_domain.PlayerId(input.PlayerId),
		generic.Name(input.AttributeName),
	)
	if err != nil {
		return DeleteAttributeValueOutput{}, err
	}

	return DeleteAttributeValueOutput{
		PlayerId:      playerId.UUID(),
		AttributeName: attributeName.String(),
	}, nil
}
