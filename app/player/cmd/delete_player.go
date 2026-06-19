package cmd

import (
	"context"
	player_domain "simpleforge/domain/player"
	"simpleforge/locallib/locallog"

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
	logger := locallog.AppLogger(ctx, domain, "delete_player")
	logger.Info("delete player started")
	logger.Debug("input", locallog.StructKey, input)

	id, err := c.deletePlayerRepo.DeletePlayer(ctx, player_domain.PlayerId(input.Id))
	if err != nil {
		return DeletePlayerOutput{}, err
	}

	output := DeletePlayerOutput{
		Id: id.UUID(),
	}

	logger.Info(
		"delete player completed",
		"player_id", output.Id,
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
