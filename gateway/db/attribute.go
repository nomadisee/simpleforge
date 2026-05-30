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

type AttributeGroupDb struct {
	Db *localdb.DB
}

func NewAttributeGroupDb(db *localdb.DB) AttributeGroupDb {
	return AttributeGroupDb{Db: db}
}

func (d AttributeGroupDb) InsertAttribute(ctx context.Context, attribute metric.Attribute) (uuid.UUID, error) {
	query := `
	INSERT INTO {{attribute}} (id, name) VALUES
	($1, $2)
	RETURNING id`

	model := d.AttributeGroupToModel(attribute)

	id, err := localdb.QueryOne(ctx, d.Db, query, localdb.OneScanner[uuid.UUID], model.Id, model.Name)
	if err != nil {
		return uuid.UUID{}, err
	}

	return id, nil
}

func (d AttributeGroupDb) InsertAttributeOptions(ctx context.Context, attributeId metric.AttributeId, options []metric.AttributeOption) ([]metric.AttributeOptionDto, error) {
	query := `
	WITH inserted AS (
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
    		RETURNING
        		id,
				attribute_id,
        		name,
        		ordering,
        		is_default
	)
		SELECT
    		id,
			attribute_id,
    		name,
    		ordering,
    		is_default
		FROM inserted
		ORDER BY ordering
	`

	ids := make([]uuid.UUID, 0, len(options))
	names := make([]string, 0, len(options))
	orderings := make([]int, 0, len(options))
	isDefaults := make([]bool, 0, len(options))

	for _, option := range options {
		ids = append(ids, option.Id().UUID())
		names = append(names, option.Name().String())
		orderings = append(orderings, option.Ordering())
		isDefaults = append(isDefaults, option.IsDefault())
	}

	models, err := localdb.Query(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[AttributeOptionModel],
		ids,
		attributeId.UUID(),
		names,
		orderings,
		isDefaults,
	)
	if err != nil {
		return nil, err
	}

	return localslice.Map(models, d.AttributeOptionModelToAttributeOptionDto), nil
}

func (d AttributeGroupDb) GetAttributeGroup(ctx context.Context, id uuid.UUID) (metric.AttributeDto, error) {
	query := `
	SELECT mgar.id, mgar.name
	FROM {{attribute_group}} mgar
	WHERE mgar.id= $1
	`

	model, err := localdb.QueryOne(ctx, d.Db, query, localdb.StructScanner[AttributeOptionModel], id)
	if err != nil {
		return metric.AttributeDto{}, err
	}

	return d.modelToAttributeGroup(model), nil
}

func (d AttributeGroupDb) GetAttributeGroups(ctx context.Context) ([]metric.AttributeDto, error) {
	query := `
	SELECT mgar.id, mgar.name
	FROM {{attribute_group}} mgar
	`

	models, err := localdb.Query(ctx, d.Db, query, localdb.StructScanner[AttributeOptionModel])
	if err != nil {
		return nil, err
	}

	return localslice.Map(models, d.modelToAttributeGroup), nil
}

func (d AttributeGroupDb) GetAttributeOptionsByAttributeId(ctx context.Context, id uuid.UUID) ([]metric.AttributeOptionDto, error) {
	query := `
	SELECT ao.id, ao.attribute_id, ao.name, ao.ordering, ao.is_default
	FROM {{attribute_options}} ao
	WHERE ao.attribute_id = $1
	ORDER BY ao.ordering
	`

	models, err := localdb.Query(ctx, d.Db, query, localdb.StructScanner[AttributeOptionModel], id)
	if err != nil {
		return []metric.AttributeOptionDto{}, err
	}

	return localslice.Map(models, d.AttributeOptionModelToAttributeOptionDto), nil
}

func (d AttributeGroupDb) GetAttributes(ctx context.Context) (map[uuid.UUID][]metric.AttributeOptionDto, error) {
	query := `
	SELECT ao.id, ao.attribute_id, ao.name, ao.ordering, ao.is_default
	FROM {{attribute_options}} ao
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
			d.AttributeOptionModelToAttributeOptionDto(model),
		)
	}

	return optionDtos, nil
}

func (d *AttributeGroupDb) AttributeGroupToModel(attributeGroup metric.Attribute) AttributeOptionModel {
	dto := attributeGroup.Dto()
	return AttributeOptionModel{
		Id:   dto.Id,
		Name: dto.Name,
	}
}

func (d *AttributeGroupDb) modelToAttributeGroup(model AttributeOptionModel) metric.AttributeDto {
	return metric.AttributeDto{
		Id:   model.Id,
		Name: model.Name,
	}
}

func (db *AttributeGroupDb) AttributeOptionModelToAttributeOptionDto(model AttributeOptionModel) metric.AttributeOptionDto {
	return metric.AttributeOptionDto{
		Id:        model.Id,
		Name:      model.Name,
		Ordering:  model.Ordering,
		IsDefault: model.IsDefault,
	}
}
