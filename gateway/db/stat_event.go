package db

import (
	"context"
	"simpleforge/domain/player"
	"simpleforge/locallib/localdb"

	"github.com/google/uuid"
)

type StatEventModel struct {
	Id       uuid.UUID `db:"id"`
	PlayerId uuid.UUID `db:"player_id"`
	StatId   uuid.UUID `db:"stat_id"`
	Value    float64   `db:"value"`
}

type StatEventDb struct {
	Db *localdb.DB
}

func NewStatEventDb(db *localdb.DB) StatEventDb {
	return StatEventDb{Db: db}
}

func (d StatEventDb) InsertStatEvent(
	ctx context.Context,
	statEvent player.StatEvent,
) error {
	query := `
        INSERT INTO {{player_stat_event}} (id, player_id, stat_id, value)
        VALUES ($1, $2, $3, $4)
    `

	model := d.statEventDtoToModel(statEvent.Dto())

	_, err := d.Db.Exec(ctx, query, model.Id, model.PlayerId, model.StatId, model.Value)
	return err
}

func (db *StatEventDb) statEventDtoToModel(dto player.StatEventDto) StatEventModel {
	return StatEventModel{
		Id:       dto.Id,
		PlayerId: dto.PlayerId,
		StatId:   dto.Stat.Id,
		Value:    dto.Value,
	}
}
