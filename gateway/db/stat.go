package db

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localdb"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type StatModel struct {
	Id       uuid.UUID `db:"id"`
	Name     string    `db:"name"`
	MinValue float64   `db:"min_value"`
	MaxValue float64   `db:"max_value"`
}

type StatDb struct {
	Db *localdb.DB
}

func NewStatDb(db *localdb.DB) StatDb {
	return StatDb{Db: db}
}

func (d StatDb) GetStatByName(ctx context.Context, name string) (metric.StatDto, error) {
	query := `
	SELECT s.id, s.name, s.min_value, s.max_value
	FROM {{stat}} s
	WHERE s.name = $1
	AND s.deleted = false
	`

	model, err := localdb.QueryOne(ctx, d.Db, query, localdb.StructScanner[StatModel], name)
	if err != nil {
		return metric.StatDto{}, err
	}

	return d.modelToStat(model), nil
}

func (d StatDb) GetStats(ctx context.Context) ([]metric.StatDto, error) {
	query := `
	SELECT s.id, s.name, s.min_value, s.max_value
	FROM {{stat}} s
	WHERE s.deleted = false
	`

	models, err := localdb.Query(ctx, d.Db, query, localdb.StructScanner[StatModel])
	if err != nil {
		return nil, err
	}

	return localslice.Map(models, d.modelToStat), nil
}

func (d StatDb) GetActiveStatByNameForUpdate(
	ctx context.Context,
	name string,
) (metric.StatDto, bool, error) {
	query := `
	SELECT s.id, s.name, s.min_value, s.max_value
	FROM {{stat}} s
	WHERE s.name = $1
	AND s.deleted = false
	FOR UPDATE
	`

	model, found, err := localdb.QueryOptional(ctx, d.Db, query, localdb.StructScanner[StatModel], name)
	if err != nil {
		return metric.StatDto{}, false, err
	}

	if !found {
		return metric.StatDto{}, false, nil
	}

	return d.modelToStat(model), true, nil
}

func (d StatDb) InsertStat(ctx context.Context, dto metric.StatDto) (metric.StatDto, error) {
	query := `
	INSERT INTO {{stat}} (id, name, min_value, max_value)
	VALUES ($1, $2, $3, $4)
	RETURNING id, name, min_value, max_value
	`

	model := d.statToModel(dto)

	inserted, err := localdb.QueryOne(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[StatModel],
		model.Id,
		model.Name,
		model.MinValue,
		model.MaxValue,
	)
	if err != nil {
		return metric.StatDto{}, err
	}

	return d.modelToStat(inserted), nil
}

func (d StatDb) UpdateStatRange(
	ctx context.Context,
	id uuid.UUID,
	min float64,
	max float64,
) (metric.StatDto, error) {
	query := `
	UPDATE {{stat}}
	SET min_value = $2,
	    max_value = $3
	WHERE id = $1
	AND deleted = false
	RETURNING id, name, min_value, max_value
	`

	updated, err := localdb.QueryOne(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[StatModel],
		id,
		min,
		max,
	)
	if err != nil {
		return metric.StatDto{}, err
	}

	return d.modelToStat(updated), nil
}

func (d StatDb) CountInvalidStatEvents(
	ctx context.Context,
	statId uuid.UUID,
	min float64,
	max float64,
) (int64, error) {
	query := `
	SELECT COUNT(*)
	FROM {{player_stat_event}}
	WHERE stat_id = $1
	AND deleted = false
	AND (value < $2 OR value > $3)
	`

	return localdb.QueryOne(ctx, d.Db, query, localdb.OneScanner[int64], statId, min, max)
}

func (d StatDb) ClampInvalidStatEvents(
	ctx context.Context,
	statId uuid.UUID,
	min float64,
	max float64,
) error {
	query := `
	UPDATE {{player_stat_event}}
	SET value = LEAST(GREATEST(value, $2), $3)
	WHERE stat_id = $1
	AND deleted = false
	AND (value < $2 OR value > $3)
	`

	_, err := d.Db.Exec(ctx, query, statId, min, max)
	return err
}

func (d StatDb) RetireInvalidStatEvents(
	ctx context.Context,
	statId uuid.UUID,
	min float64,
	max float64,
) error {
	query := `
	UPDATE {{player_stat_event}}
	SET deleted = true,
	    deleted_at = NOW()
	WHERE stat_id = $1
	AND deleted = false
	AND (value < $2 OR value > $3)
	`

	_, err := d.Db.Exec(ctx, query, statId, min, max)
	return err
}

func (d StatDb) DeleteStat(ctx context.Context, name string) (uuid.UUID, error) {
	query := `
		WITH deleted_stat AS (
			UPDATE {{stat}} s
			SET deleted = true,
				deleted_at = NOW()
			WHERE s.name = $1
			AND s.deleted = false
			RETURNING id
		),
		deleted_player_stat_events AS (
			UPDATE {{player_stat_event}} pse
			SET deleted = true,
				deleted_at = NOW()
			FROM deleted_stat ds
			WHERE pse.stat_id = ds.id
			AND pse.deleted = false
			RETURNING 1
		)
		SELECT id
		FROM deleted_stat
	`

	return localdb.QueryOne(
		ctx,
		d.Db,
		query,
		localdb.OneScanner[uuid.UUID],
		name,
	)
}

func (d *StatDb) modelToStat(model StatModel) metric.StatDto {
	return metric.StatDto{
		Id:       model.Id,
		Name:     model.Name,
		MinValue: model.MinValue,
		MaxValue: model.MaxValue,
	}
}

func (d *StatDb) statToModel(stat metric.StatDto) StatModel {
	return StatModel{
		Id:       stat.Id,
		Name:     stat.Name,
		MinValue: stat.MinValue,
		MaxValue: stat.MaxValue,
	}
}
