package queryrepo

import (
	"context"
	"simpleforge/domain/leaderboard"
)

type rankingDb interface {
	GetRankings(ctx context.Context, board leaderboard.Board) ([]leaderboard.RankingDto, error)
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
) ([]leaderboard.RankingDto, error) {
	return r.rankingDb.GetRankings(ctx, board)
}
