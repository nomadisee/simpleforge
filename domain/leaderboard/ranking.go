package leaderboard

import "github.com/google/uuid"

type RankingDto struct {
	PlayerId   uuid.UUID
	PlayerName string
	RankScore  float64
	Columns    map[string]any
}
