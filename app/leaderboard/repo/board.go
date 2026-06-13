package repo

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/leaderboard"

	"github.com/google/uuid"
)

type BoardDb interface {
	UpsertBoard(ctx context.Context, dto leaderboard.BoardDto) (uuid.UUID, error)
	GetBoard(ctx context.Context, name string) (leaderboard.BoardDto, error)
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
	id, err := r.boardDb.UpsertBoard(ctx, board.Dto())
	if err != nil {
		return leaderboard.Board{}, err
	}

	board.SetId(leaderboard.BoardID(id))

	return board, nil
}

func (c BoardRepo) GetBoard(ctx context.Context, name generic.Name) (leaderboard.Board, error) {
	boardDto, err := c.boardDb.GetBoard(ctx, name.String())
	if err != nil {
		return leaderboard.Board{}, err
	}

	return leaderboard.ReconstituteBoard(boardDto), nil
}

func (r BoardRepo) DeleteBoard(ctx context.Context, name generic.Name) (leaderboard.BoardID, error) {
	id, err := r.boardDb.DeleteBoard(ctx, name.String())
	if err != nil {
		return leaderboard.BoardID{}, err
	}

	return leaderboard.BoardID(id), nil
}
