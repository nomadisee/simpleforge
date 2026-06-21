package cmd

import (
	"context"
	player_domain "simpleforge/domain/player"
	"simpleforge/locallib/llog"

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
	logger := llog.AppLogger(ctx, domain, "update_player")
	logger.Info("update player started")
	logger.Debug("input", llog.StructKey, input)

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

	output := UpdatePlayerOutput{
		Id:   player.Id().UUID(),
		Name: player.Name().String(),
	}

	logger.Info(
		"update player completed",
		"player_id", output.Id,
		"player_name", output.Name,
		llog.DurationMsKey, llog.RequestDurationMs(ctx),
	)
	logger.Debug("output", llog.StructKey, output)

	return output, nil
}
