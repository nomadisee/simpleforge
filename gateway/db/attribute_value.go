package db

import (
	"context"
	"simpleforge/domain/player"
	"simpleforge/locallib/localdb"

	"github.com/google/uuid"
)

type AttributeValueModel struct {
	PlayerId            uuid.UUID `db:"player_id"`
	AttributeId         uuid.UUID `db:"attribute_id"`
	AttributeName       string    `db:"attribute_name"`
	AttributeOptionId   uuid.UUID `db:"attribute_option_id"`
	AttributeNameOption string    `db:"attribute_option_name"`
}

type AttributeValueDb struct {
	Db *localdb.DB
}

func NewAttributeValueDb(db *localdb.DB) AttributeValueDb {
	return AttributeValueDb{Db: db}
}

func (d AttributeValueDb) InsertAttributeValue(ctx context.Context, dto player.AttributeValueDto) error {
	query := `
		INSERT INTO {{player_attribute_value}} (player_id, attribute_id, attribute_option_id)
		VALUES ($1, $2, $3)
	`
	_, err := d.Db.Exec(ctx, query, dto.PlayerId, dto.Attribute.Id, dto.OptionId)
	return err
}

func (d AttributeValueDb) GetAttributeValue(ctx context.Context, playerId uuid.UUID, attributeId uuid.UUID) (player.AttributeValueDto, error) {
	query := `
	SELECT pse.player_id,
       		pse.attribute_id,
       		a.name  AS attribute_name,
       		pse.attribute_option_id,
       		ao.name AS attribute_option_name
		FROM {{player_attribute_value}} pse
         		JOIN {{attribute}} a ON pse.attribute_id = a.id
         		JOIN {{attribute_option}} ao ON pse.attribute_option_id = ao.id
		WHERE pse.player_id = $1
  		AND pse.attribute_id = $2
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

	return player.AttributeValueDto{
		PlayerId: playerId,
		Attribute: player.AttributeValueAttributeDto{
			Id:   model.AttributeId,
			Name: model.AttributeName,
		},
		OptionId: model.AttributeOptionId,
	}, nil
}
