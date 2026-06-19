package cmd

import (
	"context"
	player_domain "simpleforge/domain/player"
	"simpleforge/locallib/locallog"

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
	logger := locallog.AppLogger(ctx, domain, "create_player")
	logger.Info("create player started")
	logger.Debug("input", locallog.StructKey, input)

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
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
