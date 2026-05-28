package db

import (
	"context"
	"fmt"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localdb"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type AttributeGroupModel struct {
	Id   uuid.UUID
	Name string
}

type AttributeModel struct {
	Id   uuid.UUID
	Name string
}

type GroupDb struct {
	Db *localdb.DB
}

func NewGroupDb(db *localdb.DB) GroupDb {
	return GroupDb{Db: db}
}

func (d GroupDb) InsertAttributeGroup(ctx context.Context, group metric.AttributeGroup) (uuid.UUID, error) {
	query := `
	INSERT INTO {{metric_group}} (name) VALUES
	($1)
	RETURNING id`

	model := d.GroupToModel(group)

	id, err := localdb.QueryOne(ctx, d.Db, query, localdb.OneScanner[uuid.UUID], model.Name)
	if err != nil {
		return uuid.UUID{}, err
	}

	return id, nil
}

func (d GroupDb) InsertAttributes(ctx context.Context, attributes []metric.Attribute) ([]metric.AttributeDto, error) {
	query := `
	INSERT INTO {{attribute}} (name)
			SELECT name
			FROM unnest($1::text[]) AS x(name)
			RETURNING id, name
	`

	models, err := localdb.Query(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[AttributeModel],
		localslice.Map(attributes, func(a metric.Attribute) string { return a.Name().String() }),
	)
	if err != nil {
		return nil, err
	}

	orderedAttributeModels, err := orderModelsByAttributes(models, attributes)
	if err != nil {
		return nil, err
	}

	return localslice.Map(orderedAttributeModels, d.AttributeModelToAttributeDto), nil
}

func (d GroupDb) InsertAttributeGroupAttributeRelations(ctx context.Context, attributeGroup metric.AttributeGroup) error {
	const query = `
	INSERT INTO {{metric_group_attribute_rel}}
			(metric_group_id, attribute_id, ordering)
			SELECT $1, unnest($2::UUID[]), unnest($3::int[])
	`

	_, err := d.Db.Exec(
		ctx,
		query,
		attributeGroup.Id().UUID(),
		localslice.Map(attributeGroup.Attributes(), func(attribute metric.Attribute) uuid.UUID { return attribute.Id().UUID() }),
		localslice.IntSeq1N(uint(len(attributeGroup.Attributes()))),
	)
	if err != nil {
		return err
	}

	return nil
}

func (d GroupDb) GetAttributeGroup(ctx context.Context, id uuid.UUID) (metric.AttributeGroupDto, error) {
	query := `
	SELECT mgar.id, mgar.name
	FROM {{metric_group}} mgar
	WHERE mgar.id= $1
	`

	model, err := localdb.QueryOne(ctx, d.Db, query, localdb.StructScanner[AttributeGroupModel], id)
	if err != nil {
		return metric.AttributeGroupDto{}, err
	}

	return d.modelToGroup(model), nil
}

func (d GroupDb) GetAttributes(ctx context.Context, id uuid.UUID) ([]metric.AttributeDto, error) {
	query := `
	SELECT a.id, a.name
	FROM {{metric_group_attribute_rel}} mgar
	JOIN {{attribute}} a ON mgar.attribute_id = a.id
	WHERE mgar.metric_group_id = $1
	ORDER BY mgar.ordering
	`

	models, err := localdb.Query(ctx, d.Db, query, localdb.StructScanner[AttributeModel], id)
	if err != nil {
		return []metric.AttributeDto{}, err
	}

	return localslice.Map(models, d.AttributeModelToAttributeDto), nil
}

func (d *GroupDb) GroupToModel(group metric.AttributeGroup) AttributeGroupModel {
	dto := group.Dto()
	return AttributeGroupModel{
		Id:   dto.Id,
		Name: dto.Name,
	}
}

func (d *GroupDb) modelToGroup(model AttributeGroupModel) metric.AttributeGroupDto {
	return metric.AttributeGroupDto{
		Id:   model.Id,
		Name: model.Name,
	}
}

func (db *GroupDb) AttributeModelToAttributeDto(model AttributeModel) metric.AttributeDto {
	return metric.AttributeDto{
		Id:   model.Id,
		Name: model.Name,
	}
}

func orderModelsByAttributes(models []AttributeModel, attributes []metric.Attribute) ([]AttributeModel, error) {
	byName := make(map[string]AttributeModel, len(models))

	for _, model := range models {
		byName[model.Name] = model
	}

	ordered := make([]AttributeModel, 0, len(attributes))

	for _, attr := range attributes {
		name := attr.Name().String()

		model, ok := byName[name]
		if !ok {
			return nil, fmt.Errorf("inserted attribute not returned: %s", name)
		}

		ordered = append(ordered, model)
	}

	return ordered, nil
}
