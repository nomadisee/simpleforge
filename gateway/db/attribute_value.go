package db

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"
	"simpleforge/locallib/localdb"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type AttributeValueModel struct {
	PlayerId      uuid.UUID `db:"player_id"`
	AttributeId   uuid.UUID `db:"attribute_id"`
	AttributeName string    `db:"attribute_name"`

	OptionId   uuid.UUID `db:"option_id"`
	OptionName string    `db:"option_name"`
}

type AttributeValueDb struct {
	Db *localdb.DB
}

func NewAttributeValueDb(db *localdb.DB) AttributeValueDb {
	return AttributeValueDb{Db: db}
}

func (d AttributeValueDb) UpsertAttributeValue(ctx context.Context, dto player.AttributeValueDto) error {
	query := `
		INSERT INTO {{player_attribute_value}}
			(player_id, attribute_id, attribute_option_id)
		VALUES
			($1, $2, $3)
		ON CONFLICT (player_id, attribute_id) WHERE deleted = FALSE
		DO UPDATE SET
			attribute_option_id = EXCLUDED.attribute_option_id
	`

	_, err := d.Db.Exec(ctx, query, dto.PlayerId, dto.Attribute.Id, dto.Option.Id)
	return err
}

func (d AttributeValueDb) GetAttributeValue(ctx context.Context, playerId uuid.UUID, attributeId uuid.UUID) (player.AttributeValueDto, error) {
	query := `
	SELECT pav.player_id,
       		pav.attribute_id,
       		a.name  AS attribute_name,
       		pav.attribute_option_id AS option_id,
       		ao.name AS option_name
		FROM {{player_attribute_value}} pav
         		JOIN {{attribute}} a ON pav.attribute_id = a.id
         		JOIN {{attribute_option}} ao ON pav.attribute_option_id = ao.id
		WHERE pav.player_id = $1
  		AND pav.attribute_id = $2
		AND pav.deleted = false
	`

	model, err := localdb.QueryOne(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[AttributeValueModel],
		playerId,
		attributeId,
	)
	if err != nil {
		return player.AttributeValueDto{}, err
	}

	return d.modelToAttributeValueDto(model), nil
}
func (d AttributeValueDb) GetAttributeValues(ctx context.Context, playerId uuid.UUID) ([]player.AttributeValueDto, error) {
	query := `
	SELECT pav.player_id,
       		pav.attribute_id,
       		a.name  AS attribute_name,
       		pav.attribute_option_id AS option_id,
       		ao.name AS option_name
		FROM {{player_attribute_value}} pav
         		JOIN {{attribute}} a ON pav.attribute_id = a.id
         		JOIN {{attribute_option}} ao ON pav.attribute_option_id = ao.id
		WHERE pav.player_id = $1
		AND pav.deleted = false
	`

	models, err := localdb.Query(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[AttributeValueModel],
		playerId,
	)
	if err != nil {
		return nil, err
	}

	return localslice.Map(models, d.modelToAttributeValueDto), nil
}

func (d AttributeValueDb) modelToAttributeValueDto(model AttributeValueModel) player.AttributeValueDto {
	return player.AttributeValueDto{
		PlayerId: model.PlayerId,
		Attribute: metric.AttributeDto{
			Id:   model.AttributeId,
			Name: model.AttributeName,
		},
		Option: metric.AttributeOptionDto{
			Id:   model.OptionId,
			Name: model.OptionName,
		},
	}
}

type DeletedAttributeValueModel struct {
	PlayerId      uuid.UUID `db:"player_id"`
	AttributeName string    `db:"attribute_name"`
}

func (d AttributeValueDb) DeleteAttributeValue(ctx context.Context, playerId uuid.UUID, attributeName string) (uuid.UUID, string, error) {
	query := `
WITH deleted_player_attribute_value AS (
	UPDATE {{player_attribute_value}} pav
	SET deleted = true,
		deleted_at = NOW()
	FROM {{attribute}} a
	WHERE pav.attribute_id = a.id
	AND pav.player_id = $1
	AND a.name = $2
	AND pav.deleted = false
	AND a.deleted = false
	RETURNING pav.player_id, $2 as attribute_name
)
SELECT player_id, attribute_name
FROM deleted_player_attribute_value
	`

	model, err := localdb.QueryOne(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[DeletedAttributeValueModel],
		playerId,
		attributeName,
	)
	if err != nil {
		return uuid.UUID{}, "", err
	}

	return model.PlayerId, model.AttributeName, nil
}
