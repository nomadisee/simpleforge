package query

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/llog"
	"simpleforge/locallib/lslice"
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
	logger := llog.AppLogger(ctx, domain, "get_stats")
	logger.Info("get stats started")

	stats, err := q.statsRepo.GetStats(ctx)
	if err != nil {
		return GetStatsOutput{}, err
	}

	output := GetStatsOutput{
		Stats: lslice.Map(stats, q.statToGetStatByNameOutput),
	}

	logger.Info(
		"get stats completed",
		"result_count", len(output.Stats),
		llog.DurationMsKey, llog.RequestDurationMs(ctx),
	)
	logger.Debug("output", llog.StructKey, output)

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
