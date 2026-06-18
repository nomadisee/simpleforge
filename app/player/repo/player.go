package repo

import (
	"context"
	"simpleforge/domain/player"
	"simpleforge/locallib/localerr"

	"github.com/google/uuid"
)

type playerDb interface {
	GetPlayerById(ctx context.Context, playerId uuid.UUID) (player.PlayerDto, error)
	InsertPlayer(ctx context.Context, dto player.PlayerDto) error
	UpdatePlayer(ctx context.Context, dto player.PlayerDto) error
	DeletePlayer(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
}

type PlayerRepo struct {
	playerDb playerDb
}

func NewPlayerRepo(playerDb playerDb) PlayerRepo {
	return PlayerRepo{
		playerDb: playerDb,
	}
}

func (r PlayerRepo) GetPlayerById(ctx context.Context, playerId player.PlayerId) (player.Player, error) {
	dto, err := r.playerDb.GetPlayerById(ctx, playerId.UUID())
	if err != nil {
		return player.Player{}, err
	}

	return player.ReconstitutePlayer(dto), nil
}

func (r PlayerRepo) CreatePlayer(ctx context.Context, p player.Player) (player.Player, error) {
	err := r.playerDb.InsertPlayer(ctx, p.Dto())
	if localerr.IsUniqueViolation(err) {
		return player.Player{}, localerr.Conflictf("player with id %q already exists", "try again later", p.Id().UUID())
	}
	if err != nil {
		return player.Player{}, err
	}

	return p, nil
}

func (r PlayerRepo) UpdatePlayer(ctx context.Context, p player.Player) (player.Player, error) {
	err := r.playerDb.UpdatePlayer(ctx, p.Dto())
	if err != nil {
		return player.Player{}, err
	}

	return p, nil
}

func (r PlayerRepo) DeletePlayer(ctx context.Context, id player.PlayerId) (player.PlayerId, error) {
	deletedId, err := r.playerDb.DeletePlayer(ctx, id.UUID())
	if err != nil {
		return player.PlayerId{}, err
	}

	return player.PlayerId(deletedId), nil
}
