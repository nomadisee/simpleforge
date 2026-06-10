package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/leaderboard"
)

type boardDb interface {
	GetBoard(ctx context.Context, name string) (leaderboard.BoardDto, error)
}

type BoardRepo struct {
	boardDb boardDb
}

func NewBoardQueryRepo(boardDb boardDb) BoardRepo {
	return BoardRepo{
		boardDb: boardDb,
	}
}

func (c BoardRepo) GetBoard(ctx context.Context, name generic.Name) (leaderboard.Board, error) {
	boardDto, err := c.boardDb.GetBoard(ctx, name.String())
	if err != nil {
		return leaderboard.Board{}, err
	}

	return leaderboard.ReconstituteBoard(boardDto), nil
}
