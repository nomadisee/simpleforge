package cmd

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/leaderboard"
	"simpleforge/locallib/llog"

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
	logger := llog.AppLogger(ctx, domain, "delete_board")
	logger.Info("delete board started")
	logger.Debug("input", llog.StructKey, input)

	id, err := c.deleteBoardRepo.DeleteBoard(ctx, generic.Name(input.Name))
	if err != nil {
		return DeleteBoardOutput{}, err
	}

	output := DeleteBoardOutput{
		Id:   id.UUID(),
		Name: input.Name,
	}

	logger.Info(
		"delete board completed",
		"board_id", output.Id,
		"board_name", output.Name,
		llog.DurationMsKey, llog.RequestDurationMs(ctx),
	)
	logger.Debug("output", llog.StructKey, output)

	return output, nil
}
