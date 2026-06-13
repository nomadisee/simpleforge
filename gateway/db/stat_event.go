package db

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localdb"
	"simpleforge/locallib/localerr"
	"time"

	"github.com/google/uuid"
)

type StatEventSearchModel struct {
	Id        uuid.UUID `db:"id"`
	PlayerId  uuid.UUID `db:"player_id"`
	StatName  string    `db:"stat_name"`
	Value     float64   `db:"value"`
	CreatedAt time.Time `db:"created_at"`
}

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

func (d StatEventDb) GetStatEventsByPlayer(
	ctx context.Context,
	playerId uuid.UUID,
	stats map[string]metric.StatDto,
	statName *string,
	limit int,
	offset int,
) ([]event.StatEventSearchDto, error) {
	query := `
	SELECT
		pse.id,
		pse.player_id,
		s.name AS stat_name,
		pse.value,
		pse.created_at
	FROM {{player_stat_event}} pse
	JOIN {{stat}} s
		ON s.id = pse.stat_id
		AND s.deleted = false
	WHERE pse.player_id = $1
	AND pse.deleted = false
	AND ($2::TEXT IS NULL OR s.name = $2)
	ORDER BY pse.created_at DESC, pse.id DESC
	LIMIT $3
	OFFSET $4
	`

	models, err := localdb.Query(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[StatEventSearchModel],
		playerId,
		statName,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}

	dtos := make([]event.StatEventSearchDto, 0, len(models))
	for _, model := range models {
		if dto, ok := stats[model.StatName]; ok {
			dtos = append(dtos, d.statEventModelToDto(dto, model))
		} else {
			return nil, localerr.Validationf("stat %q does not exist", model.StatName)
		}
	}

	return dtos, nil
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

func (db *StatEventDb) statEventModelToDto(dto metric.StatDto, model StatEventSearchModel) event.StatEventSearchDto {
	return event.StatEventSearchDto{
		Id:        model.Id,
		PlayerId:  model.PlayerId,
		StatName:  model.StatName,
		Value:     model.Value,
		CreatedAt: model.CreatedAt,
	}
}
