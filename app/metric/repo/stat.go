package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"
)

type statDb interface {
	GetStats(ctx context.Context) ([]metric.StatDto, error)
	GetStatByName(ctx context.Context, name string) (metric.StatDto, error)
}

type StatQuery struct {
	statDb statDb
}

func NewStatQuery(statDb statDb) StatQuery {
	return StatQuery{
		statDb: statDb,
	}
}

func (c StatQuery) GetStatByName(ctx context.Context, name generic.Name) (metric.Stat, error) {
	statDto, err := c.statDb.GetStatByName(ctx, name.String())
	return metric.ReconstituteStat(statDto), err
}

func (c StatQuery) GetStats(ctx context.Context) ([]metric.Stat, error) {
	statDtos, err := c.statDb.GetStats(ctx)
	if err != nil {
		return nil, err
	}

	return localslice.Map(statDtos, metric.ReconstituteStat), err
}
