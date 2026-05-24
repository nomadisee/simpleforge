package cmd

import (
	"context"
	"simpleforge/domain/metric"
)

type GroupRepo interface {
	InsertGroup(ctx context.Context, group metric.Group) (metric.Group, error)
}

type GroupCmd struct {
	groupRepo GroupRepo
}

func NewGroupCmd(groupRepo GroupRepo) GroupCmd {
	return GroupCmd{
		groupRepo: groupRepo,
	}
}

func (c GroupCmd) Execute(ctx context.Context, group metric.Group) (metric.Group, error) {
	return c.groupRepo.InsertGroup(ctx, group)
}
