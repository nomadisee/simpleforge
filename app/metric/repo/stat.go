package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
)

type statDb interface {
	GetStats(ctx context.Context) ([]metric.StatDto, error)
	GetStatByName(ctx context.Context, name string) (metric.StatDto, error)
	InsertStat(ctx context.Context, stat metric.StatDto) error
}

type StatRepo struct {
	statDb statDb
}

func NewStatRepo(statDb statDb) StatRepo {
	return StatRepo{
		statDb: statDb,
	}
}

func (c StatRepo) GetStatByName(ctx context.Context, name generic.Name) (metric.Stat, error) {
	statDto, err := c.statDb.GetStatByName(ctx, name.String())
	return metric.ReconstituteStat(statDto), err
}

func (c StatRepo) GetStats(ctx context.Context) ([]metric.Stat, error) {
	statDtos, err := c.statDb.GetStats(ctx)
	if err != nil {
		return nil, err
	}

	return localslice.Map(statDtos, metric.ReconstituteStat), err
}

func (r StatRepo) InsertStat(ctx context.Context, stat metric.Stat) (metric.Stat, error) {
	err := r.statDb.InsertStat(ctx, stat.Dto())
	if localerr.IsUniqueViolation(err) {
		return metric.Stat{}, localerr.Conflictf("stat name %q has already been used", stat.Name())
	}
	if err != nil {
		return metric.Stat{}, err
	}

	return stat, nil
}
