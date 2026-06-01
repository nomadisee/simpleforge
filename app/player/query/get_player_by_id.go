package query

import (
	"context"
	"simpleforge/domain/player"

	"github.com/google/uuid"
)

type PlayerRepo interface {
	GetPlayerById(ctx context.Context, playerId player.PlayerID) (player.Player, error)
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
	player, err := q.playerRepo.GetPlayerById(ctx, player.PlayerID(input.Id))
	if err != nil {
		return GetPlayerByIdOutput{}, err
	}

	return GetPlayerByIdOutput{
		Id:   player.Id().UUID(),
		Name: player.Name().String(),
	}, nil
}
