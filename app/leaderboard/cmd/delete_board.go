package cmd

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/leaderboard"

	"github.com/google/uuid"
)

type DeleteBoardRepo interface {
	DeleteBoard(ctx context.Context, name generic.Name) (leaderboard.BoardID, error)
}

type DeleteBoardInput struct {
	Name string
}

type DeleteBoardOutput struct {
	Id   uuid.UUID
	Name string
}

type DeleteBoardCmd struct {
	deleteBoardRepo DeleteBoardRepo
}

func NewDeleteBoardCmd(deleteBoardRepo DeleteBoardRepo) DeleteBoardCmd {
	return DeleteBoardCmd{
		deleteBoardRepo: deleteBoardRepo,
	}
}

func (c DeleteBoardCmd) Execute(ctx context.Context, input DeleteBoardInput) (DeleteBoardOutput, error) {
	id, err := c.deleteBoardRepo.DeleteBoard(ctx, generic.Name(input.Name))
	if err != nil {
		return DeleteBoardOutput{}, err
	}

	return DeleteBoardOutput{
		Id:   id.UUID(),
		Name: input.Name,
	}, nil
}
