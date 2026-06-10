package leaderboard

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(createBoardCommand CreateBoardCommand, getBoardQuery GetBoardQuery) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostBoard(createBoardCommand),
		NewGetBoard(getBoardQuery),
	)
}
