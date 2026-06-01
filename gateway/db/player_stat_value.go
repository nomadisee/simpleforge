package db

import (
	"context"
	"simpleforge/domain/metric"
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
	stat metric.Stat,
) (player.PlayerStatValueDto, error) {
	query := `
	SELECT SUM(value) AS value
	FROM player_stat_event pse
	WHERE pse.player_id = $1
	AND pse.stat_id = $2
	`

	model, err := localdb.QueryOne(
		ctx,
		d.Db,
		query,
		localdb.StructScanner[PlayerStatValueModel],
		playerId.UUID(),
		stat.Id().UUID(),
	)
	if err != nil {
		return player.PlayerStatValueDto{}, err
	}

	return player.PlayerStatValueDto{
		PlayerID: playerId.UUID(),
		StatName: stat.Name(),
		Value:    model.Value,
	}, nil
}
