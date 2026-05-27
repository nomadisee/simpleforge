package db

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localdb"

	"github.com/google/uuid"
)

type GroupModel struct {
	Id   uuid.UUID
	Name string
}

type GroupDb struct {
	Db *localdb.DB
}

func NewGroupDb(db *localdb.DB) GroupDb {
	return GroupDb{Db: db}
}

func (d GroupDb) InsertGroup(ctx context.Context, group metric.Group) (uuid.UUID, error) {
	query := `
	INSERT INTO {{metric_group}} (name) VALUES
	($1)
	RETURNING id`

	model := d.GroupToModel(group)

	id, err := localdb.QueryOne(ctx, d.Db, query, localdb.OneScanner[uuid.UUID], model.Name)
	if err != nil {
		return uuid.UUID{}, err
	}

	return id, nil
}

func (db *GroupDb) GroupToModel(group metric.Group) GroupModel {
	dto := group.Dto()
	return GroupModel{
		Id:   dto.Id,
		Name: dto.Name,
	}
}
