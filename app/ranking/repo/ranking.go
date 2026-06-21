package repo

import (
	"context"
	"simpleforge/domain/filter"
	"simpleforge/domain/leaderboard"
	"simpleforge/locallib/llog"
)

type rankingDb interface {
	GetRankings(ctx context.Context, board leaderboard.Board, filter *filter.Filter) ([]leaderboard.RankingDto, error)
}

type RankingRepo struct {
	rankingDb rankingDb
}

func NewRankingQueryRepo(rankingDb rankingDb) RankingRepo {
	return RankingRepo{
		rankingDb: rankingDb,
	}
}

func (r RankingRepo) GetRankings(
	ctx context.Context,
	board leaderboard.Board,
	filter *filter.Filter,
) ([]leaderboard.RankingDto, error) {
	logger := llog.AppLogger(ctx, domain, "get_rankings")

	rankings, err := r.rankingDb.GetRankings(ctx, board, filter)
	if err != nil {
		logger.Error("failed to get rankings", llog.ErrorKey, err)
		return nil, err
	}

	return rankings, nil
}
