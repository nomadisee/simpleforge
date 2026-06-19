package query

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/locallog"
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
	logger := locallog.AppLogger(ctx, domain, "get_stats")
	logger.Info("get stats started")

	stats, err := q.statsRepo.GetStats(ctx)
	if err != nil {
		return GetStatsOutput{}, err
	}

	output := GetStatsOutput{
		Stats: localslice.Map(stats, q.statToGetStatByNameOutput),
	}

	logger.Info(
		"get stats completed",
		"result_count", len(output.Stats),
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}

func (q StatsQuery) statToGetStatByNameOutput(stat metric.Stat) GetStatByNameOutput {
	return GetStatByNameOutput{
		Id:   stat.Id().UUID(),
		Name: stat.Name().String(),
		Min:  stat.ValueRange().Min(),
		Max:  stat.ValueRange().Max(),
	}
}
