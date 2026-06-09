package leaderboard

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(createBoardCommand CreateBoardCommand) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostBoard(createBoardCommand),
	)
}
