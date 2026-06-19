package repo

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/leaderboard"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/locallog"

	"github.com/google/uuid"
)

type BoardDb interface {
	UpsertBoard(ctx context.Context, dto leaderboard.BoardDto) (uuid.UUID, error)
	UpsertBoards(ctx context.Context, dtos []leaderboard.BoardDto) error
	GetBoard(ctx context.Context, name string) (leaderboard.BoardDto, error)
	GetBoards(ctx context.Context) ([]leaderboard.BoardDto, error)
	DeleteBoard(ctx context.Context, name string) (uuid.UUID, error)
}

type BoardRepo struct {
	boardDb BoardDb
}

func NewBoardRepo(boardDb BoardDb) BoardRepo {
	return BoardRepo{
		boardDb: boardDb,
	}
}

func (r BoardRepo) UpsertBoard(ctx context.Context, board leaderboard.Board) (leaderboard.Board, error) {
	logger := locallog.AppLogger(ctx, domain, "upsert_board")

	id, err := r.boardDb.UpsertBoard(ctx, board.Dto())
	if err != nil {
		logger.Error("failed to upsert board", locallog.ErrorKey, err)
		return leaderboard.Board{}, err
	}

	board.SetId(leaderboard.BoardID(id))

	return board, nil
}

func (r BoardRepo) UpsertBoards(ctx context.Context, boards []leaderboard.Board) error {
	logger := locallog.AppLogger(ctx, domain, "upsert_boards")

	dtos := make([]leaderboard.BoardDto, 0, len(boards))
	for _, board := range boards {
		dtos = append(dtos, board.Dto())
	}

	err := r.boardDb.UpsertBoards(ctx, dtos)
	if err != nil {
		logger.Error("failed to upsert boards", locallog.ErrorKey, err)
		return err
	}

	return nil
}

func (c BoardRepo) GetBoard(ctx context.Context, name generic.Name) (leaderboard.Board, error) {
	logger := locallog.AppLogger(ctx, domain, "get_board")

	boardDto, err := c.boardDb.GetBoard(ctx, name.String())
	if err != nil {
		if localerr.IsNoRows(err) || localerr.Is(err, localerr.KindNotFound) {
			logger.Warn("failed to get board because board was not found", "board_name", name.String(), locallog.ErrorKey, err)
		} else {
			logger.Error("failed to get board", "board_name", name.String(), locallog.ErrorKey, err)
		}
		return leaderboard.Board{}, err
	}

	return leaderboard.ReconstituteBoard(boardDto), nil
}

func (r BoardRepo) GetBoards(ctx context.Context) ([]leaderboard.Board, error) {
	logger := locallog.AppLogger(ctx, domain, "get_boards")

	dtos, err := r.boardDb.GetBoards(ctx)
	if err != nil {
		logger.Error("failed to get boards", locallog.ErrorKey, err)
		return nil, err
	}

	boards := make([]leaderboard.Board, 0, len(dtos))
	for _, dto := range dtos {
		boards = append(boards, leaderboard.ReconstituteBoard(dto))
	}

	return boards, nil
}

func (r BoardRepo) DeleteBoard(ctx context.Context, name generic.Name) (leaderboard.BoardID, error) {
	logger := locallog.AppLogger(ctx, domain, "delete_board")

	id, err := r.boardDb.DeleteBoard(ctx, name.String())
	if err != nil {
		if localerr.IsNoRows(err) || localerr.Is(err, localerr.KindNotFound) {
			logger.Warn("failed to delete board because board was not found", "board_name", name.String(), locallog.ErrorKey, err)
		} else {
			logger.Error("failed to delete board", "board_name", name.String(), locallog.ErrorKey, err)
		}
		return leaderboard.BoardID{}, err
	}

	return leaderboard.BoardID(id), nil
}
