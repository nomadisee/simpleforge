package leaderboard

import (
	"simpleforge/locallib/lendpoint"
)

func Endpoints(createBoardCommand CreateBoardCommand, getBoardQuery GetBoardQuery, deleteBoardCommand DeleteBoardCommand) []lendpoint.Config {
	return lendpoint.Endpoints(
		NewPostBoard(createBoardCommand),
		NewGetBoard(getBoardQuery),
		NewDeleteBoard(deleteBoardCommand),
	)
}
