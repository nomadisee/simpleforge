package query

import (
	"context"
	"simpleforge/domain/player"
	"simpleforge/locallib/locallog"

	"github.com/google/uuid"
)

type PlayerRepo interface {
	GetPlayerById(ctx context.Context, playerId player.PlayerId) (player.Player, error)
}

type GetPlayerByIdInput struct {
	Id uuid.UUID
}

type GetPlayerByIdOutput struct {
	Id   uuid.UUID
	Name string
}

type GetPlayerByIdQuery struct {
	playerRepo PlayerRepo
}

func NewGetPlayerByIdQuery(playerRepo PlayerRepo) GetPlayerByIdQuery {
	return GetPlayerByIdQuery{
		playerRepo: playerRepo,
	}
}

func (q GetPlayerByIdQuery) Execute(ctx context.Context, input GetPlayerByIdInput) (GetPlayerByIdOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "get_player_by_id")
	logger.Info("get player by id started")
	logger.Debug("input", locallog.StructKey, input)

	player, err := q.playerRepo.GetPlayerById(ctx, player.PlayerId(input.Id))
	if err != nil {
		return GetPlayerByIdOutput{}, err
	}

	output := GetPlayerByIdOutput{
		Id:   player.Id().UUID(),
		Name: player.Name().String(),
	}

	logger.Info(
		"get player by id completed",
		"player_id", output.Id,
		"player_name", output.Name,
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
