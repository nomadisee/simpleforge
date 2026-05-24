package query

import (
	"context"
	"simpleforge/domain/metric"
)

type GroupCache interface {
	GetGroups(ctx context.Context) (map[metric.GroupId]metric.Group, bool, error)
}

type GroupDb interface {
	GetGroups(ctx context.Context) (map[metric.GroupId]metric.Group, error)
}

type GroupQuery struct {
	groupCache GroupCache
	groupDb    GroupDb
}

func NewGroupQuery(groupCache GroupCache, groupRepo GroupDb) GroupQuery {
	return GroupQuery{
		groupCache: groupCache,
		groupDb:    groupRepo,
	}
}

func (c GroupQuery) GetGroups(ctx context.Context) (map[metric.GroupId]metric.Group, error) {
	if groups, ok, err := c.groupCache.GetGroups(ctx); ok {
		return groups, nil
	} else if err != nil {
		return nil, err
	}

	groups, err := c.groupDb.GetGroups(ctx)
	if err != nil {
		return nil, err
	}

	return groups, nil
}
