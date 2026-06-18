package db

import (
	"context"
	"simpleforge/domain/player"
	"simpleforge/locallib/localdb"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type PlayerModel struct {
	Id   uuid.UUID `db:"id"`
	Name string    `db:"name"`
}

type PlayerDb struct {
	Db *localdb.DB
}

func NewPlayerDb(db *localdb.DB) PlayerDb {
	return PlayerDb{Db: db}
}

func (d PlayerDb) InsertPlayer(
	ctx context.Context,
	dto player.PlayerDto,
) error {
	query := `
        INSERT INTO {{player}} (id, name)
        VALUES ($1, $2)
    `

	model := d.playerToModel(dto)

	_, err := d.Db.Exec(ctx, query, model.Id, model.Name)
	return err
}

func (d PlayerDb) UpdatePlayer(
	ctx context.Context,
	dto player.PlayerDto,
) error {
	query := `
		UPDATE {{player}}
		SET
			name = $2
		WHERE id = $1
		AND deleted = false
	`

	model := d.playerToModel(dto)

	result, err := d.Db.Exec(
		ctx,
		query,
		model.Id,
		model.Name,
	)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return localerr.NotFoundf(
			"player %s not found",
			"inspect player name",
			model.Id,
		)
	}

	return nil
}

func (d PlayerDb) GetPlayerById(ctx context.Context, id uuid.UUID) (player.PlayerDto, error) {
	query := `
	SELECT s.id, s.name
	FROM {{player}} s
	WHERE s.id= $1
	AND s.deleted = false
	`

	model, err := localdb.QueryOne(ctx, d.Db, query, localdb.StructScanner[PlayerModel], id)
	if err != nil {
		return player.PlayerDto{}, err
	}

	return d.modelToPlayer(model), nil
}

func (d PlayerDb) GetPlayers(ctx context.Context) ([]player.PlayerDto, error) {
	query := `
	SELECT s.id, s.name
	FROM {{player}} s
	WHERE s.deleted = false
	`

	models, err := localdb.Query(ctx, d.Db, query, localdb.StructScanner[PlayerModel])
	if err != nil {
		return nil, err
	}

	return localslice.Map(models, d.modelToPlayer), nil
}

func (d PlayerDb) DeletePlayer(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	query := `
		WITH deleted_player AS (
			UPDATE {{player}} p
			SET deleted = true,
				deleted_at = NOW()
			WHERE p.id = $1
			AND p.deleted = false
			RETURNING id
		),
		deleted_player_stat_events AS (
			UPDATE {{player_stat_event}} pse
			SET deleted = true,
				deleted_at = NOW()
			FROM deleted_player dp
			WHERE pse.player_id = dp.id
			AND pse.deleted = false
			RETURNING 1
		),
		deleted_player_attribute_values AS (
			UPDATE {{player_attribute_value}} pav
			SET deleted = true,
				deleted_at = NOW()
			FROM deleted_player dp
			WHERE pav.player_id = dp.id
			AND pav.deleted = false
			RETURNING 1
		)
		SELECT id
		FROM deleted_player
	`

	return localdb.QueryOne(
		ctx,
		d.Db,
		query,
		localdb.OneScanner[uuid.UUID],
		id,
	)
}

func (d *PlayerDb) modelToPlayer(model PlayerModel) player.PlayerDto {
	return player.PlayerDto{
		Id:   model.Id,
		Name: model.Name,
	}
}

func (d *PlayerDb) playerToModel(player player.PlayerDto) PlayerModel {
	return PlayerModel{
		Id:   player.Id,
		Name: player.Name,
	}
}
