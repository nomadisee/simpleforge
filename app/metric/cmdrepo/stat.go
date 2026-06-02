package cmdrepo

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"
)

type StatDb interface {
	InsertStat(ctx context.Context, stat metric.StatDto) error
}

type StatRepo struct {
	statDb StatDb
}

func NewStatRepo(statDb StatDb) StatRepo {
	return StatRepo{
		statDb: statDb,
	}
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
