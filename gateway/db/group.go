package db

import (
	"context"
	"simpleforge/domain/metric"

	"github.com/google/uuid"
	"github.com/jackc/pgx"
)

type GroupModel struct {
	Id   uuid.UUID
	Name string
}

type GroupDb struct {
	conn *pgx.Conn
}

func NewGroupDb(db *pgx.Conn) GroupDb {
	return GroupDb{conn: db}
}

func (db *GroupDb) InsertGroup(ctx context.Context, group metric.Group) (uuid.UUID, error) {
	query := `
	INSERT INTO metric_group (id, name) VALUES
	($1, $2)
	RETURNING id`

	var id uuid.UUID
	model := db.GroupToModel(group)

	err := db.conn.QueryRow(
		query,
		`
		INSERT INTO metric_group (name)
		VALUES ($1)
		RETURNING id
		`,
		model.Name,
	).Scan(&id)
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
