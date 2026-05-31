package query

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"
)

type StatsRepo interface {
	GetStats(ctx context.Context) ([]metric.Stat, error)
}

type GetStatsOutput struct {
	Stats []GetStatByNameOutput
}

type StatsQuery struct {
	statsRepo StatsRepo
}

func NewStatsQuery(statsRepo StatsRepo) StatsQuery {
	return StatsQuery{
		statsRepo: statsRepo,
	}
}

func (q StatsQuery) Execute(ctx context.Context) (GetStatsOutput, error) {
	stats, err := q.statsRepo.GetStats(ctx)
	if err != nil {
		return GetStatsOutput{}, err
	}

	return GetStatsOutput{
		Stats: localslice.Map(stats, q.statToGetStatByNameOutput),
	}, nil
}

func (q StatsQuery) statToGetStatByNameOutput(stat metric.Stat) GetStatByNameOutput {
	return GetStatByNameOutput{
		Id:   stat.Id().UUID(),
		Name: stat.Name().String(),
		Min:  stat.ValueRange().Min(),
		Max:  stat.ValueRange().Max(),
	}
}
