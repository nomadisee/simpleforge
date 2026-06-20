package leaderboard

import (
	"simpleforge/locallib/localendpoint"
	"time"
)

var _ = localendpoint.ErrorResponse{}

type DocPostBoardRequest struct {
	Name       string                   `json:"name" example:"points"`
	Columns    []PostBoardColumnRequest `json:"columns"`
	Formula    string                   `json:"formula" example:"See Formula Language docs"`
	StartDate  time.Time                `json:"start_date" example:"2026-01-01T00:00:00Z"`
	EndDate    *time.Time               `json:"end_date,omitempty" example:"2026-03-01T00:00:00Z"`
	LowestWins bool                     `json:"lowest_wins" example:"false"`
}

// docPostBoard godoc
//
//	@Summary	Upsert leaderboard
//	@Tags		Leaderboards
//	@Param		tenant	path	string			true	"Tenant"
//	@Param		request	body	DocPostBoardRequest	true	"Request body"
//	@Success	200		{object}	PostBoardResponse
//	@Failure	default	{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/leaderboard [post]
func docPostBoard() {}

// docGetBoard godoc
//
//	@Summary	Get leaderboard
//	@Tags		Leaderboards
//	@Param		tenant		path	string	true	"Tenant"
//	@Param		board_name	query	string	true	"Leaderboard name"
//	@Success	200			{object}	GetBoardResponse
//	@Failure	default		{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/leaderboard [get]
func docGetBoard() {}

// docDeleteBoard godoc
//
//	@Summary	Delete leaderboard
//	@Tags		Leaderboards
//	@Param		tenant		path	string	true	"Tenant"
//	@Param		board_name	query	string	true	"Leaderboard name"
//	@Success	200			{object}	DeleteBoardResponse
//	@Failure	default		{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/leaderboard [delete]
func docDeleteBoard() {}
