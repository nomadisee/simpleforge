package db

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/player"
	"simpleforge/locallib/localdb"
)

type StatValueModel struct {
	Value float64 `db:"value"`
}

type StatValueDb struct {
	Db *localdb.DB
}

func NewStatValueDb(db *localdb.DB) StatValueDb {
	return StatValueDb{Db: db}
}

func (d StatValueDb) GetStatValue(
	ctx context.Context,
	playerId player.PlayerID,
	statName generic.Name,
) (player.StatValueDto, error) {
	query := `
	SELECT COALESCE(SUM(value), 0) AS value
	FROM player_stat_event pse
	WHERE pse.player_id = $1
  	AND pse.stat_id =	(SELECT s.id
                     	FROM stat s
                     	WHERE s.name = $2)
	`

	model, err := localdb.QueryOne(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[StatValueModel],
		playerId.UUID(),
		statName.String(),
	)
	if err != nil {
		return player.StatValueDto{}, err
	}

	return player.StatValueDto{
		PlayerID: playerId.UUID(),
		StatName: statName.String(),
		Value:    model.Value,
	}, nil
}
