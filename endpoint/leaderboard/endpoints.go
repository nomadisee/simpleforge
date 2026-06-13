package leaderboard

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(createBoardCommand CreateBoardCommand, getBoardQuery GetBoardQuery, deleteBoardCommand DeleteBoardCommand) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostBoard(createBoardCommand),
		NewGetBoard(getBoardQuery),
		NewDeleteBoard(deleteBoardCommand),
	)
}
