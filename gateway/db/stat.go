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
	WHERE s.name= $1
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
