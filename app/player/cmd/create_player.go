package cmd

import (
	"context"
	player_domain "simpleforge/domain/player"
	"simpleforge/locallib/llog"

	"github.com/google/uuid"
)

type CreatePlayerRepo interface {
	CreatePlayer(ctx context.Context, player player_domain.Player) (player_domain.Player, error)
}

type CreatePlayerInput struct {
	Name string
}

type CreatePlayerOutput struct {
	Id   uuid.UUID
	Name string
}

type CreatePlayerCmd struct {
	playerRepo CreatePlayerRepo
}

func NewCreatePlayerCmd(playerRepo CreatePlayerRepo) CreatePlayerCmd {
	return CreatePlayerCmd{
		playerRepo: playerRepo,
	}
}

func (c CreatePlayerCmd) Execute(ctx context.Context, input CreatePlayerInput) (CreatePlayerOutput, error) {
	logger := llog.AppLogger(ctx, domain, "create_player")
	logger.Info("create player started")
	logger.Debug("input", llog.StructKey, input)

	player, err := player_domain.NewPlayer(player_domain.PlayerDto{
		Name: input.Name,
	})
	if err != nil {
		return CreatePlayerOutput{}, err
	}

	player, err = c.playerRepo.CreatePlayer(ctx, player)
	if err != nil {
		return CreatePlayerOutput{}, err
	}

	output := CreatePlayerOutput{
		Id:   player.Id().UUID(),
		Name: player.Name().String(),
	}

	logger.Info(
		"create player completed",
		"player_id", output.Id,
		"player_name", output.Name,
		llog.DurationMsKey, llog.RequestDurationMs(ctx),
	)
	logger.Debug("output", llog.StructKey, output)

	return output, nil
}
