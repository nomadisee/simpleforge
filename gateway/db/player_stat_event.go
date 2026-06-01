package db

import (
	"context"
	"simpleforge/domain/player"
	"simpleforge/locallib/localdb"

	"github.com/google/uuid"
)

type PlayerStatEventModel struct {
	Id       uuid.UUID `db:"id"`
	PlayerId uuid.UUID `db:"player_id"`
	StatId   uuid.UUID `db:"stat_id"`
	Value    float64   `db:"value"`
}

type PlayerStatEventDb struct {
	Db *localdb.DB
}

func NewPlayerStatEventDb(db *localdb.DB) PlayerStatEventDb {
	return PlayerStatEventDb{Db: db}
}

func (d PlayerStatEventDb) InsertPlayerStatEvent(
	ctx context.Context,
	playerStatEvent player.PlayerStatEvent,
) error {
	query := `
        INSERT INTO {{player_stat_event}} (id, player_id, stat_id, value)
        VALUES ($1, $2, $3, $4)
    `

	model := d.playerStatEventDtoToModel(playerStatEvent.Dto())

	_, err := d.Db.Exec(ctx, query, model.Id, model.PlayerId, model.StatId, model.Value)
	return err
}

func (db *PlayerStatEventDb) playerStatEventDtoToModel(dto player.PlayerStatEventDto) PlayerStatEventModel {
	return PlayerStatEventModel{
		Id:       dto.Id,
		PlayerId: dto.PlayerId,
		StatId:   dto.Stat.Id,
		Value:    dto.Value,
	}
}
