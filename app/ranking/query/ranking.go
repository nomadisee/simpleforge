package query

import (
	"context"
	"simpleforge/domain/filter"
	"simpleforge/domain/generic"
	"simpleforge/domain/leaderboard"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type RankingBoardRepo interface {
	GetBoard(ctx context.Context, name generic.Name) (leaderboard.Board, error)
}

type RankingsRepo interface {
	GetRankings(ctx context.Context, board leaderboard.Board, Filter *filter.Filter) ([]leaderboard.RankingDto, error)
}

type GetRankingsInput struct {
	Name   string
	Filter *filter.Filter
}

type GetRankingsNameInput struct {
}

type GetRankingsOutput struct {
	Rankings []GetRankingOutput
}

type GetRankingColumnOutput struct {
	ColumnType string
	Name       string
	Value      any
}

type GetRankingOutput struct {
	Rank       int
	PlayerId   uuid.UUID
	PlayerName string
	RankScore  float64
	Columns    []GetRankingColumnOutput
}

type GetRankingsQuery struct {
	boardRepo    RankingBoardRepo
	rankingsRepo RankingsRepo
}

func NewGetRankingsQuery(
	boardRepo RankingBoardRepo,
	rankingsRepo RankingsRepo,
) GetRankingsQuery {
	return GetRankingsQuery{
		boardRepo:    boardRepo,
		rankingsRepo: rankingsRepo,
	}
}

func (q GetRankingsQuery) Execute(
	ctx context.Context,
	input GetRankingsInput,
) (GetRankingsOutput, error) {
	var rankings []leaderboard.RankingDto

	err := localctx.WithinTx(ctx, func(ctx context.Context) error {
		board, err := q.boardRepo.GetBoard(ctx, generic.Name(input.Name))
		if err != nil {
			return err
		}

		rankings, err = q.rankingsRepo.GetRankings(ctx, board, input.Filter)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return GetRankingsOutput{}, err
	}

	return GetRankingsOutput{
		Rankings: q.rankingDtosToOutputs(rankings),
	}, nil
}

func (q GetRankingsQuery) rankingDtosToOutputs(
	rankings []leaderboard.RankingDto,
) []GetRankingOutput {
	outputs := make([]GetRankingOutput, 0, len(rankings))
	for i, ranking := range rankings {
		outputs = append(outputs, q.rankingDtoToOutput(i+1, ranking))
	}

	return outputs
}

func (q GetRankingsQuery) rankingDtoToOutput(
	rank int,
	ranking leaderboard.RankingDto,
) GetRankingOutput {
	return GetRankingOutput{
		Rank:       rank,
		PlayerId:   ranking.PlayerId,
		PlayerName: ranking.PlayerName,
		RankScore:  ranking.RankScore,
		Columns:    localslice.Map(ranking.Columns, q.rankingColumnDtoToOutput),
	}
}

func (q GetRankingsQuery) rankingColumnDtoToOutput(
	column leaderboard.RankingColumnDto,
) GetRankingColumnOutput {
	return GetRankingColumnOutput{
		ColumnType: column.ColumnType,
		Name:       column.Name,
		Value:      column.Value,
	}
}
