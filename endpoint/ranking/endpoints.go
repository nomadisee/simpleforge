package ranking

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(
	getRankingsQuery GetRankingsQuery,
) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostRankings(getRankingsQuery),
	)
}
