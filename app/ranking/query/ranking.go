package query

import (
	"context"
	"simpleforge/domain/filter"
	"simpleforge/domain/generic"
	"simpleforge/domain/leaderboard"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/locallog"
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
	Filter *GetRankingsFilterInput
}

type GetRankingsFilterInput struct {
	AttributeFilters [][]GetRankingsAttributeFilterInput
	StatFilters      []GetRankingsStatFilterInput
	Pagination       *GetRankingsPaginationInput
	Percentile       *int
}

type GetRankingsAttributeFilterInput struct {
	Name       string
	OptionName string
}

type GetRankingsStatFilterInput struct {
	Name string
	Min  *float64
	Max  *float64
}

type GetRankingsPaginationInput struct {
	Limit  int
	Offset int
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
	Rank        int
	PlayerCount int
	PlayerId    uuid.UUID
	PlayerName  string
	RankScore   float64
	Columns     []GetRankingColumnOutput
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
	logger := locallog.AppLogger(ctx, domain, "get_rankings")
	logger.Info("get rankings started")
	logger.Debug("input", locallog.StructKey, input)

	var board leaderboard.Board
	var rankings []leaderboard.RankingDto

	rankingFilter, err := q.buildFilter(input.Filter)
	if err != nil {
		return GetRankingsOutput{}, err
	}

	err = localctx.WithinTx(ctx, func(ctx context.Context) error {
		board, err = q.boardRepo.GetBoard(ctx, generic.Name(input.Name))
		if err != nil {
			return err
		}

		rankings, err = q.rankingsRepo.GetRankings(ctx, board, rankingFilter)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return GetRankingsOutput{}, err
	}

	output := GetRankingsOutput{
		Rankings: q.rankingDtosToOutputs(rankings),
	}

	limit, offset, percentile := q.rankingSummary(input.Filter)

	logger.Info(
		"get rankings completed",
		"board_name", input.Name,
		"result_count", len(output.Rankings),
		"limit", limit,
		"offset", offset,
		"percentile", percentile,
		"lowest_wins", board.LowestWins(),
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}

func (q GetRankingsQuery) rankingSummary(input *GetRankingsFilterInput) (int, int, any) {
	if input == nil {
		return 0, 0, nil
	}

	var limit int
	var offset int
	if input.Pagination != nil {
		limit = input.Pagination.Limit
		offset = input.Pagination.Offset
	}

	var percentile any
	if input.Percentile != nil {
		percentile = *input.Percentile
	}

	return limit, offset, percentile
}

func (q GetRankingsQuery) buildFilter(input *GetRankingsFilterInput) (*filter.Filter, error) {
	if input == nil {
		return nil, nil
	}

	var percentile *generic.Percentile
	if input.Percentile != nil {
		p, err := generic.NewPercentile(*input.Percentile)
		if err != nil {
			return nil, err
		}
		percentile = &p
	}

	pagination, err := q.buildPagination(input.Pagination)
	if err != nil {
		return nil, err
	}

	return &filter.Filter{
		AttributeFilters: q.buildAttributeFilters(input.AttributeFilters),
		StatFilters:      q.buildStatFilters(input.StatFilters),
		Pagination:       pagination,
		Percentile:       percentile,
	}, nil
}

func (q GetRankingsQuery) buildAttributeFilters(
	inputs [][]GetRankingsAttributeFilterInput,
) [][]filter.AttributeFilter {
	if len(inputs) == 0 {
		return nil
	}

	attributeFilters := make([][]filter.AttributeFilter, 0, len(inputs))
	for _, inputGroup := range inputs {
		group := make([]filter.AttributeFilter, 0, len(inputGroup))
		for _, input := range inputGroup {
			group = append(group, filter.AttributeFilter{
				Name:       input.Name,
				OptionName: input.OptionName,
			})
		}

		attributeFilters = append(attributeFilters, group)
	}

	return attributeFilters
}

func (q GetRankingsQuery) buildStatFilters(inputs []GetRankingsStatFilterInput) []filter.StatFilter {
	if len(inputs) == 0 {
		return nil
	}

	statFilters := make([]filter.StatFilter, 0, len(inputs))
	for _, input := range inputs {
		statFilters = append(statFilters, filter.StatFilter{
			Name: input.Name,
			Min:  input.Min,
			Max:  input.Max,
		})
	}

	return statFilters
}

func (q GetRankingsQuery) buildPagination(input *GetRankingsPaginationInput) (*filter.Pagination, error) {
	if input == nil {
		return nil, nil
	}

	pagination, err := filter.NewPagination(input.Limit, input.Offset)
	if err != nil {
		return nil, err
	}

	return &pagination, nil
}

func (q GetRankingsQuery) rankingDtosToOutputs(
	rankings []leaderboard.RankingDto,
) []GetRankingOutput {
	outputs := make([]GetRankingOutput, 0, len(rankings))
	for _, ranking := range rankings {
		outputs = append(outputs, q.rankingDtoToOutput(ranking))
	}

	return outputs
}

func (q GetRankingsQuery) rankingDtoToOutput(
	ranking leaderboard.RankingDto,
) GetRankingOutput {
	return GetRankingOutput{
		Rank:        ranking.Rank,
		PlayerCount: ranking.PlayerCount,
		PlayerId:    ranking.PlayerId,
		PlayerName:  ranking.PlayerName,
		RankScore:   ranking.RankScore,
		Columns:     localslice.Map(ranking.Columns, q.rankingColumnDtoToOutput),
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
