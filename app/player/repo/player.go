package cmdrepo

import (
	"context"
	player_domain "simpleforge/domain/player"
	"simpleforge/locallib/localerr"

	"github.com/google/uuid"
)

type playerDb interface {
	GetPlayerById(ctx context.Context, playerId uuid.UUID) (player_domain.PlayerDto, error)
	InsertPlayer(ctx context.Context, dto player_domain.PlayerDto) error
}

type PlayerRepo struct {
	playerDb playerDb
}

func NewPlayerRepo(playerDb playerDb) PlayerRepo {
	return PlayerRepo{
		playerDb: playerDb,
	}
}

func (r PlayerRepo) GetPlayerById(ctx context.Context, playerId player_domain.PlayerId) (player_domain.Player, error) {
	dto, err := r.playerDb.GetPlayerById(ctx, playerId.UUID())
	if err != nil {
		return player_domain.Player{}, err
	}

	return player_domain.ReconstitutePlayer(dto), nil
}

func (r PlayerRepo) CreatePlayer(ctx context.Context, player player_domain.Player) (player_domain.Player, error) {
	err := r.playerDb.InsertPlayer(ctx, player.Dto())
	if localerr.IsUniqueViolation(err) {
		return player_domain.Player{}, localerr.Conflictf("player with id %q already exists", player.Id().UUID())
	}
	if err != nil {
		return player_domain.Player{}, err
	}

	return player, nil
}
