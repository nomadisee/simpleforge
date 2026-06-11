package leaderboard

import "github.com/google/uuid"

type RankingColumnDto struct {
	ColumnType string
	Name       string
	Value      any
}

type RankingDto struct {
	PlayerId    uuid.UUID
	PlayerName  string
	Rank        int
	PlayerCount int
	RankScore   float64
	Columns     []RankingColumnDto
}
