package db

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/player"
	"simpleforge/locallib/localdb"
)

type PlayerStatValueModel struct {
	Value float64 `db:"value"`
}

type PlayerStatValueDb struct {
	Db *localdb.DB
}

func NewPlayerStatValueDb(db *localdb.DB) PlayerStatValueDb {
	return PlayerStatValueDb{Db: db}
}

func (d PlayerStatValueDb) GetPlayerStatValue(
	ctx context.Context,
	playerId player.PlayerID,
	statName generic.Name,
) (player.PlayerStatValueDto, error) {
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
		localdb.StructScanner[PlayerStatValueModel],
		playerId.UUID(),
		statName.String(),
	)
	if err != nil {
		return player.PlayerStatValueDto{}, err
	}

	return player.PlayerStatValueDto{
		PlayerID: playerId.UUID(),
		StatName: statName.String(),
		Value:    model.Value,
	}, nil
}
