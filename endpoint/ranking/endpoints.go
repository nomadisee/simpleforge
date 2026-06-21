package ranking

import (
	"simpleforge/locallib/lendpoint"
)

func Endpoints(
	getRankingsQuery GetRankingsQuery,
) []lendpoint.Config {
	return lendpoint.Endpoints(
		NewPostRankings(getRankingsQuery),
	)
}
