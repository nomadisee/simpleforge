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

func (d StatDb) InsertStat(
	ctx context.Context,
	dto metric.StatDto,
) error {
	query := `
        INSERT INTO {{stat}} (id, name, min_value, max_value)
        VALUES ($1, $2, $3, $4)
    `

	model := d.statToModel(dto)

	_, err := d.Db.Exec(ctx, query, model.Id, model.Name, model.MinValue, model.MaxValue)
	return err
}

func (d StatDb) GetStatByName(ctx context.Context, name string) (metric.StatDto, error) {
	query := `
	SELECT s.id, s.name, s.min_value, s.max_value
	FROM {{stat}} s
	WHERE s.name= $1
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
