package db

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localdb"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type AttributeOptionModel struct {
	Id          uuid.UUID `db:"id"`
	AttributeId uuid.UUID `db:"attribute_id"`
	Name        string    `db:"name"`
	Ordering    int       `db:"ordering"`
	IsDefault   bool      `db:"is_default"`
}

type AttributeModel struct {
	Id   uuid.UUID `db:"id"`
	Name string    `db:"name"`
}

type AttributeDb struct {
	Db *localdb.DB
}

func NewAttributeDb(db *localdb.DB) AttributeDb {
	return AttributeDb{Db: db}
}

func (d AttributeDb) InsertAttributeWithOptions(
	ctx context.Context,
	dto metric.AttributeDto,
) error {
	insertAttribute := `
        INSERT INTO {{attribute}} (id, name)
        VALUES ($1, $2)
    `

	insertOptions := `
        INSERT INTO {{attribute_option}}
            (id, attribute_id, name, ordering, is_default)
        SELECT
            id,
            $2,
            name,
            ordering,
            is_default
        FROM unnest(
            $1::UUID[],
            $3::TEXT[],
            $4::INT[],
            $5::BOOL[]
        ) AS x(id, name, ordering, is_default)
    `

	var ids []uuid.UUID
	var names []string
	var orderings []int
	var isDefaults []bool

	for _, option := range dto.Options {
		ids = append(ids, option.Id)
		names = append(names, option.Name)
		orderings = append(orderings, option.Ordering)
		isDefaults = append(isDefaults, option.IsDefault)
	}

	return d.Db.Batch(ctx, func(b *localdb.Batch) error {
		b.Exec(
			insertAttribute,
			dto.Id,
			dto.Name,
		)

		b.Exec(
			insertOptions,
			ids,
			dto.Id,
			names,
			orderings,
			isDefaults,
		)

		return nil
	})
}

func (d AttributeDb) GetAttributeByName(ctx context.Context, name string) (metric.AttributeDto, error) {
	query := `
	SELECT a.id, a.name
	FROM {{attribute}} a
	WHERE a.name = $1
	AND a.deleted = false
	`

	model, err := localdb.QueryOne(ctx, d.Db, query, localdb.StructScanner[AttributeModel], name)
	if err != nil {
		return metric.AttributeDto{}, err
	}

	return d.modelToAttribute(model), nil
}

func (d AttributeDb) GetAttributes(ctx context.Context) ([]metric.AttributeDto, error) {
	query := `
	SELECT a.id, a.name
	FROM {{attribute}} a
	WHERE a.deleted = false
	`

	models, err := localdb.Query(ctx, d.Db, query, localdb.StructScanner[AttributeModel])
	if err != nil {
		return nil, err
	}

	return localslice.Map(models, d.modelToAttribute), nil
}

func (d AttributeDb) GetAttributeOptionsByAttributeId(ctx context.Context, id uuid.UUID) ([]metric.AttributeOptionDto, error) {
	query := `
	SELECT ao.id, ao.attribute_id, ao.name, ao.ordering, ao.is_default
	FROM {{attribute_option}} ao
	WHERE ao.attribute_id = $1
	AND ao.deleted = false
	ORDER BY ao.ordering
	`

	models, err := localdb.Query(ctx, d.Db, query, localdb.StructScanner[AttributeOptionModel], id)
	if err != nil {
		return []metric.AttributeOptionDto{}, err
	}

	return localslice.Map(models, d.attributeOptionModelToAttributeOptionDto), nil
}

func (d AttributeDb) GetAttributeOptions(ctx context.Context) (map[uuid.UUID][]metric.AttributeOptionDto, error) {
	query := `
	SELECT ao.id, ao.attribute_id, ao.name, ao.ordering, ao.is_default
	FROM {{attribute_option}} ao
	WHERE ao.deleted = false
	ORDER BY ao.ordering
	`

	models, err := localdb.Query(ctx, d.Db, query, localdb.StructScanner[AttributeOptionModel])
	if err != nil {
		return nil, err
	}

	optionDtos := make(map[uuid.UUID][]metric.AttributeOptionDto)
	for _, model := range models {
		if _, ok := optionDtos[model.AttributeId]; !ok {
			optionDtos[model.AttributeId] = make([]metric.AttributeOptionDto, 0)
		}

		optionDtos[model.AttributeId] = append(
			optionDtos[model.AttributeId],
			d.attributeOptionModelToAttributeOptionDto(model),
		)
	}

	return optionDtos, nil
}

func (d *AttributeDb) modelToAttribute(model AttributeModel) metric.AttributeDto {
	return metric.AttributeDto{
		Id:   model.Id,
		Name: model.Name,
	}
}

func (db *AttributeDb) attributeOptionModelToAttributeOptionDto(model AttributeOptionModel) metric.AttributeOptionDto {
	return metric.AttributeOptionDto{
		Id:        model.Id,
		Name:      model.Name,
		Ordering:  model.Ordering,
		IsDefault: model.IsDefault,
	}
}
