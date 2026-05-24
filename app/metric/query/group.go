package query

import (
	"context"
	"simpleforge/domain/metric"
)

type GroupRepo interface {
	GetGroups(ctx context.Context) (map[metric.GroupId]metric.Group, error)
}

type GroupQuery struct {
	groupRepo GroupRepo
}

func NewGroupQuery(groupRepo GroupRepo) GroupQuery {
	return GroupQuery{
		groupRepo: groupRepo,
	}
}

func (c GroupQuery) GetGroups(ctx context.Context) (map[metric.GroupId]metric.Group, error) {
	return c.groupRepo.GetGroups(ctx)
}
