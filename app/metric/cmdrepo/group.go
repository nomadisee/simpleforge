package cmdrepo

import (
	"context"
	"simpleforge/domain/metric"

	"github.com/google/uuid"
)

type GroupDb interface {
	InsertGroup(ctx context.Context, group metric.Group) (uuid.UUID, error)
}

type GroupRepo struct {
	groupDb GroupDb
}

func NewGroupRepo(groupDb GroupDb) GroupRepo {
	return GroupRepo{
		groupDb: groupDb,
	}
}

func (r GroupRepo) InsertGroup(ctx context.Context, group metric.Group) (metric.Group, error) {
	uuid, err := r.groupDb.InsertGroup(ctx, group)
	if err != nil {
		return group, err
	}

	group.SetId(uuid)

	return group, nil
}
