package db

import (
	"context"
	"simpleforge/domain/player"
	"simpleforge/locallib/localdb"

	"github.com/google/uuid"
)

type StatValueModel struct {
	Name  string  `db:"name"`
	Value float64 `db:"value"`
}

type StatValueDb struct {
	Db *localdb.DB
}

func NewStatValueDb(db *localdb.DB) StatValueDb {
	return StatValueDb{Db: db}
}

func (d StatValueDb) GetStatValues(
	ctx context.Context,
	playerId uuid.UUID,
) ([]player.StatValueDto, error) {
	query := `
	SELECT
    	s.name,
    	COALESCE(SUM(value), 0) AS value
	FROM {{player_stat_event}} pse
	JOIN {{stat}} s ON pse.stat_id = s.id
	WHERE pse.player_id = $1
	AND pse.deleted = false
	AND s.deleted = false
	GROUP BY s.name
	`

	models, err := localdb.Query(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[StatValueModel],
		playerId,
	)
	if err != nil {
		return nil, err
	}

	statValueDtos := make([]player.StatValueDto, 0, len(models))
	for _, model := range models {
		statValueDtos = append(statValueDtos, d.modelToStatValueDto(playerId, model))
	}

	return statValueDtos, nil
}

func (d StatValueDb) GetStatValue(
	ctx context.Context,
	playerId uuid.UUID,
	statName string,
) (player.StatValueDto, error) {
	query := `
	SELECT
    	s.name,
    	COALESCE(SUM(value), 0) AS value
	FROM {{player_stat_event}} pse
	JOIN {{stat}} s ON pse.stat_id = s.id
	WHERE pse.player_id = $1
	AND s.name = $2
	AND pse.deleted = false
	AND s.deleted = false
	GROUP BY s.name
	`

	model, err := localdb.QueryOne(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[StatValueModel],
		playerId,
		statName,
	)
	if err != nil {
		return player.StatValueDto{}, err
	}

	return d.modelToStatValueDto(playerId, model), nil
}

func (d StatValueDb) modelToStatValueDto(playerId uuid.UUID, model StatValueModel) player.StatValueDto {
	return player.StatValueDto{
		PlayerId: playerId,
		Name:     model.Name,
		Value:    model.Value,
	}
}
