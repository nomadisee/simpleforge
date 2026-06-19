package repo

import (
	"context"
	"simpleforge/domain/player"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/locallog"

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
	logger := locallog.AppLogger(ctx, domain, "get_player_by_id")

	dto, err := r.playerDb.GetPlayerById(ctx, playerId.UUID())
	if err != nil {
		if localerr.IsNoRows(err) || localerr.Is(err, localerr.KindNotFound) {
			logger.Warn("failed to get player by id because player was not found", "player_id", playerId.UUID(), locallog.ErrorKey, err)
		} else {
			logger.Error("failed to get player by id", "player_id", playerId.UUID(), locallog.ErrorKey, err)
		}
		return player.Player{}, err
	}

	return player.ReconstitutePlayer(dto), nil
}

func (r PlayerRepo) CreatePlayer(ctx context.Context, p player.Player) (player.Player, error) {
	logger := locallog.AppLogger(ctx, domain, "create_player")

	err := r.playerDb.InsertPlayer(ctx, p.Dto())
	if localerr.IsUniqueViolation(err) {
		logger.Warn("create player rejected by unique constraint", locallog.ErrorKey, err)
		return player.Player{}, localerr.Conflictf("player with id %q already exists", "try again later", p.Id().UUID())
	}
	if err != nil {
		logger.Error("failed to create player", locallog.ErrorKey, err)
		return player.Player{}, err
	}

	return p, nil
}

func (r PlayerRepo) UpdatePlayer(ctx context.Context, p player.Player) (player.Player, error) {
	logger := locallog.AppLogger(ctx, domain, "update_player")

	err := r.playerDb.UpdatePlayer(ctx, p.Dto())
	if err != nil {
		if localerr.IsNoRows(err) || localerr.Is(err, localerr.KindNotFound) {
			logger.Warn("failed to update player because player was not found", "player_id", p.Id().UUID(), locallog.ErrorKey, err)
		} else {
			logger.Error("failed to update player", "player_id", p.Id().UUID(), locallog.ErrorKey, err)
		}
		return player.Player{}, err
	}

	return p, nil
}

func (r PlayerRepo) DeletePlayer(ctx context.Context, id player.PlayerId) (player.PlayerId, error) {
	logger := locallog.AppLogger(ctx, domain, "delete_player")

	deletedId, err := r.playerDb.DeletePlayer(ctx, id.UUID())
	if err != nil {
		if localerr.IsNoRows(err) || localerr.Is(err, localerr.KindNotFound) {
			logger.Warn("failed to delete player because player was not found", "player_id", id.UUID(), locallog.ErrorKey, err)
		} else {
			logger.Error("failed to delete player", "player_id", id.UUID(), locallog.ErrorKey, err)
		}
		return player.PlayerId{}, err
	}

	return player.PlayerId(deletedId), nil
}
