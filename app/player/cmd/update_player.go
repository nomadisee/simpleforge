package cmd

import (
	"context"
	player_domain "simpleforge/domain/player"
	"simpleforge/locallib/locallog"

	"github.com/google/uuid"
)

type UpdatePlayerRepo interface {
	UpdatePlayer(ctx context.Context, player player_domain.Player) (player_domain.Player, error)
}

type UpdatePlayerInput struct {
	Id   uuid.UUID
	Name string
}

type UpdatePlayerOutput struct {
	Id   uuid.UUID
	Name string
}

type UpdatePlayerCmd struct {
	playerRepo UpdatePlayerRepo
}

func NewUpdatePlayerCmd(playerRepo UpdatePlayerRepo) UpdatePlayerCmd {
	return UpdatePlayerCmd{
		playerRepo: playerRepo,
	}
}

func (c UpdatePlayerCmd) Execute(ctx context.Context, input UpdatePlayerInput) (UpdatePlayerOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "update_player")
	logger.Info("update player started")
	logger.Debug("input", locallog.StructKey, input)

	player, err := player_domain.NewPlayer(player_domain.PlayerDto{
		Name: input.Name,
	})
	if err != nil {
		return UpdatePlayerOutput{}, err
	}

	player.SetId(player_domain.PlayerId(input.Id))

	player, err = c.playerRepo.UpdatePlayer(ctx, player)
	if err != nil {
		return UpdatePlayerOutput{}, err
	}

	logger.Info("update player completed", locallog.DurationMsKey, locallog.RequestDurationMs(ctx))

	return UpdatePlayerOutput{
		Id:   player.Id().UUID(),
		Name: player.Name().String(),
	}, nil
}
