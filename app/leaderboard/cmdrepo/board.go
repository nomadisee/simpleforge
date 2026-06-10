package cmdrepo

import (
	"context"
	"simpleforge/domain/leaderboard"
	"simpleforge/locallib/localerr"
)

type BoardDb interface {
	InsertBoard(ctx context.Context, dto leaderboard.BoardDto) error
}

type BoardRepo struct {
	boardDb BoardDb
}

func NewBoardCommandRepo(boardDb BoardDb) BoardRepo {
	return BoardRepo{
		boardDb: boardDb,
	}
}

func (r BoardRepo) InsertBoard(ctx context.Context, board leaderboard.Board) (leaderboard.Board, error) {
	err := r.boardDb.InsertBoard(ctx, board.Dto())
	if localerr.IsUniqueViolation(err) {
		return leaderboard.Board{}, localerr.Conflictf("board name %q has already been used", board.Name())
	}
	if err != nil {
		return leaderboard.Board{}, err
	}

	return board, nil
}
