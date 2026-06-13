package cmd

import (
	"context"
	player_domain "simpleforge/domain/player"

	"github.com/google/uuid"
)

type DeletePlayerRepo interface {
	DeletePlayer(ctx context.Context, playerId player_domain.PlayerId) (player_domain.PlayerId, error)
}

type DeletePlayerInput struct {
	Id uuid.UUID
}

type DeletePlayerOutput struct {
	Id uuid.UUID
}

type DeletePlayerCmd struct {
	deletePlayerRepo DeletePlayerRepo
}

func NewDeletePlayerCmd(deletePlayerRepo DeletePlayerRepo) DeletePlayerCmd {
	return DeletePlayerCmd{
		deletePlayerRepo: deletePlayerRepo,
	}
}

func (c DeletePlayerCmd) Execute(ctx context.Context, input DeletePlayerInput) (DeletePlayerOutput, error) {
	id, err := c.deletePlayerRepo.DeletePlayer(ctx, player_domain.PlayerId(input.Id))
	if err != nil {
		return DeletePlayerOutput{}, err
	}

	return DeletePlayerOutput{
		Id: id.UUID(),
	}, nil
}
