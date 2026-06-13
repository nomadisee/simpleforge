package db

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localdb"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type AttributeOptionModel struct {
	Id          uuid.UUID `db:"id"`
	AttributeId uuid.UUID `db:"attribute_id"`
	Name        string    `db:"name"`
	Ordering    int       `db:"ordering"`
}

type AttributeModel struct {
	Id   uuid.UUID `db:"id"`
	Name string    `db:"name"`
}

type AttributeWithOptionModel struct {
	AttributeId    uuid.UUID `db:"attribute_id"`
	AttributeName  string    `db:"attribute_name"`
	OptionId       uuid.UUID `db:"option_id"`
	OptionName     string    `db:"option_name"`
	OptionOrdering int       `db:"option_ordering"`
}

type AttributeDb struct {
	Db *localdb.DB
}

func NewAttributeDb(db *localdb.DB) AttributeDb {
	return AttributeDb{Db: db}
}

func (d AttributeDb) UpsertAttributeWithOptions(
	ctx context.Context,
	dto metric.AttributeDto,
) (metric.AttributeDto, error) {
	var out metric.AttributeDto

	err := localctx.WithinTx(ctx, func(txCtx context.Context) error {
		attribute, err := d.upsertAttribute(txCtx, dto)
		if err != nil {
			return err
		}

		if err := d.moveActiveAttributeOptionsToTemporaryOrdering(txCtx, attribute.Id, dto.Options); err != nil {
			return err
		}

		models, err := d.syncAttributeOptions(txCtx, attribute, dto.Options)
		if err != nil {
			return err
		}

		out = d.attributeWithOptionModelsToDto(models)
		return nil
	})
	if err != nil {
		return metric.AttributeDto{}, err
	}

	return out, nil
}

func (d AttributeDb) upsertAttribute(
	ctx context.Context,
	dto metric.AttributeDto,
) (AttributeModel, error) {
	query := `
		INSERT INTO {{attribute}} (id, name, deleted, deleted_at)
		VALUES ($1, $2, false, NULL)
		ON CONFLICT (name) WHERE deleted = false
		DO UPDATE SET
			name = EXCLUDED.name,
			deleted = false,
			deleted_at = NULL
		RETURNING id, name
	`

	return localdb.QueryOne(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[AttributeModel],
		dto.Id,
		dto.Name,
	)
}

func (d AttributeDb) moveActiveAttributeOptionsToTemporaryOrdering(
	ctx context.Context,
	attributeId uuid.UUID,
	options []metric.AttributeOptionDto,
) error {
	query := `
		WITH option_input AS (
			SELECT ordering
			FROM unnest($2::INT[]) AS x(ordering)
		),
		active_options AS (
			SELECT
				ao.id,
				ROW_NUMBER() OVER (ORDER BY ao.ordering, ao.id) AS row_num,
				(
					GREATEST(
						COALESCE(MAX(ao.ordering) OVER (), 0),
						COALESCE((SELECT MAX(ordering) FROM option_input), 0)
					)
					+ COUNT(*) OVER ()
					+ 1000
				) AS safe_base
			FROM {{attribute_option}} ao
			WHERE ao.attribute_id = $1
			AND ao.deleted = false
		)
		UPDATE {{attribute_option}} ao
		SET ordering = active_options.safe_base + active_options.row_num
		FROM active_options
		WHERE ao.id = active_options.id
	`

	_, err := d.Db.Exec(ctx, query, attributeId, attributeOptionOrderings(options))
	return err
}

func (d AttributeDb) syncAttributeOptions(
	ctx context.Context,
	attribute AttributeModel,
	options []metric.AttributeOptionDto,
) ([]AttributeWithOptionModel, error) {
	query := `
		WITH option_input AS (
			SELECT
				id,
				name,
				ordering
			FROM unnest(
				$3::UUID[],
				$4::TEXT[],
				$5::INT[]
			) AS x(id, name, ordering)
		),
		upsert_options AS (
			INSERT INTO {{attribute_option}}
				(id, attribute_id, name, ordering, deleted, deleted_at)
			SELECT
				option_input.id,
				$1,
				option_input.name,
				option_input.ordering,
				false,
				NULL
			FROM option_input
			ON CONFLICT (attribute_id, name) WHERE deleted = false
			DO UPDATE SET
				ordering = EXCLUDED.ordering,
				deleted = false,
				deleted_at = NULL
			RETURNING
				id,
				attribute_id,
				name,
				ordering
		),
		deleted_options AS (
			UPDATE {{attribute_option}} ao
			SET deleted = true,
				deleted_at = NOW()
			WHERE ao.attribute_id = $1
			AND ao.deleted = false
			AND NOT EXISTS (
				SELECT 1
				FROM option_input
				WHERE option_input.name = ao.name
			)
			RETURNING ao.id
		),
		deleted_player_attribute_values AS (
			UPDATE {{player_attribute_value}} pav
			SET deleted = true,
				deleted_at = NOW()
			FROM deleted_options dopt
			WHERE pav.attribute_option_id = dopt.id
			AND pav.deleted = false
			RETURNING 1
		)
		SELECT
			$1 AS attribute_id,
			$2 AS attribute_name,
			upsert_options.id AS option_id,
			upsert_options.name AS option_name,
			upsert_options.ordering AS option_ordering
		FROM upsert_options
		ORDER BY upsert_options.ordering
	`

	ids, names, orderings := attributeOptionValues(options)

	return localdb.Query(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[AttributeWithOptionModel],
		attribute.Id,
		attribute.Name,
		ids,
		names,
		orderings,
	)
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
	SELECT ao.id, ao.attribute_id, ao.name, ao.ordering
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
	SELECT ao.id, ao.attribute_id, ao.name, ao.ordering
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

func (d AttributeDb) DeleteAttribute(ctx context.Context, name string) (uuid.UUID, error) {
	query := `
		WITH deleted_attribute AS (
			UPDATE {{attribute}} a
			SET deleted = true,
				deleted_at = NOW()
			WHERE a.name = $1
			AND a.deleted = false
			RETURNING id
		),
		deleted_options AS (
			UPDATE {{attribute_option}} ao
			SET deleted = true,
				deleted_at = NOW()
			FROM deleted_attribute da
			WHERE ao.attribute_id = da.id
			AND ao.deleted = false
			RETURNING 1
		),
		deleted_player_attribute_values AS (
			UPDATE {{player_attribute_value}} pav
			SET deleted = true,
				deleted_at = NOW()
			FROM deleted_attribute da
			WHERE pav.attribute_id = da.id
			AND pav.deleted = false
			RETURNING 1
		)
		SELECT id
		FROM deleted_attribute
	`

	return localdb.QueryOne(
		ctx,
		d.Db,
		query,
		localdb.OneScanner[uuid.UUID],
		name,
	)
}

func (d *AttributeDb) modelToAttribute(model AttributeModel) metric.AttributeDto {
	return metric.AttributeDto{
		Id:   model.Id,
		Name: model.Name,
	}
}

func (d *AttributeDb) attributeOptionModelToAttributeOptionDto(model AttributeOptionModel) metric.AttributeOptionDto {
	return metric.AttributeOptionDto{
		Id:       model.Id,
		Name:     model.Name,
		Ordering: model.Ordering,
	}
}

func (d *AttributeDb) attributeWithOptionModelsToDto(models []AttributeWithOptionModel) metric.AttributeDto {
	if len(models) == 0 {
		return metric.AttributeDto{}
	}

	return metric.AttributeDto{
		Id:   models[0].AttributeId,
		Name: models[0].AttributeName,
		Options: localslice.Map(models, func(model AttributeWithOptionModel) metric.AttributeOptionDto {
			return metric.AttributeOptionDto{
				Id:       model.OptionId,
				Name:     model.OptionName,
				Ordering: model.OptionOrdering,
			}
		}),
	}
}

func attributeOptionValues(options []metric.AttributeOptionDto) ([]uuid.UUID, []string, []int) {
	ids := make([]uuid.UUID, 0, len(options))
	names := make([]string, 0, len(options))
	orderings := make([]int, 0, len(options))

	for _, option := range options {
		ids = append(ids, option.Id)
		names = append(names, option.Name)
		orderings = append(orderings, option.Ordering)
	}

	return ids, names, orderings
}

func attributeOptionOrderings(options []metric.AttributeOptionDto) []int {
	orderings := make([]int, 0, len(options))

	for _, option := range options {
		orderings = append(orderings, option.Ordering)
	}

	return orderings
}
