package leaderboard

import (
	"context"
	"fmt"
	"simpleforge/app/leaderboard/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type DeleteBoardCommand interface {
	Execute(ctx context.Context, input cmd.DeleteBoardInput) (cmd.DeleteBoardOutput, error)
}

type DeleteBoardResponse struct {
	Id   uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Name string    `json:"name" example:"points"`
}

func NewDeleteBoard(deleteBoardCommand DeleteBoardCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (DeleteBoardResponse, error) {
		response, err := deleteBoardCommand.Execute(
			ctx,
			cmd.DeleteBoardInput{
				Name: localendpoint.MustQueryParam[string](r.Params(), localendpoint.BoardName),
			},
		)
		if err != nil {
			return DeleteBoardResponse{}, err
		}

		return DeleteBoardResponse{
			Id:   response.Id,
			Name: response.Name,
		}, nil
	}

	return localendpoint.HandlerConfig[any, DeleteBoardResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/leaderboard", localendpoint.Tenant)),
		Method:  localendpoint.DELETE,
		Handler: handler,
	}.WithQueryParams(localendpoint.BoardName)
}
