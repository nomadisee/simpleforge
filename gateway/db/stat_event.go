package db

import (
	"context"
	"simpleforge/domain/event"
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
	statEvent event.StatEventDto,
) error {
	query := `
        INSERT INTO {{player_stat_event}} (id, player_id, stat_id, value)
        VALUES ($1, $2, $3, $4)
    `

	model := d.statEventDtoToModel(statEvent)

	_, err := d.Db.Exec(ctx, query, model.Id, model.PlayerId, model.StatId, model.Value)

	return err
}

func (d StatEventDb) DeleteStatEvent(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	query := `
		UPDATE {{player_stat_event}} pse
		SET deleted = true,
			deleted_at = NOW()
		WHERE pse.id = $1
		AND pse.deleted = false
		RETURNING id
	`

	return localdb.QueryOne(
		ctx,
		d.Db,
		query,
		localdb.OneScanner[uuid.UUID],
		id,
	)
}

func (db *StatEventDb) statEventDtoToModel(dto event.StatEventDto) StatEventModel {
	return StatEventModel{
		Id:       dto.Id,
		PlayerId: dto.PlayerId,
		StatId:   dto.Stat.Id,
		Value:    dto.Value,
	}
}
