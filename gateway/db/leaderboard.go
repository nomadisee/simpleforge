package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"simpleforge/domain/leaderboard"
	"simpleforge/locallib/localdb"
	"time"

	"github.com/google/uuid"
)

type BoardModel struct {
	Id         uuid.UUID       `db:"id"`
	Name       string          `db:"name"`
	Columns    json.RawMessage `db:"columns"`
	Formula    json.RawMessage `db:"formula"`
	StartDate  time.Time       `db:"start_date"`
	EndDate    sql.NullTime    `db:"end_date"`
	LowestWins bool            `db:"lowest_wins"`
}

type LeaderboardDb struct {
	Db *localdb.DB
}

func NewLeaderboardDb(db *localdb.DB) LeaderboardDb {
	return LeaderboardDb{Db: db}
}

func (db LeaderboardDb) InsertBoard(ctx context.Context, dto leaderboard.BoardDto) error {
	query := `
	INSERT INTO {{leaderboard}} (id, name, columns, formula, start_date, end_date, lowest_wins)
	VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	model, err := db.boardDtoToModel(dto)
	if err != nil {
		return err
	}

	_, err = db.Db.Exec(ctx, query,
		model.Id,
		model.Name,
		model.Columns,
		model.Formula,
		model.StartDate,
		model.EndDate,
		model.LowestWins,
	)

	return err
}

func (db LeaderboardDb) boardDtoToModel(dto leaderboard.BoardDto) (BoardModel, error) {
	columnsJson, err := json.Marshal(dto.Columns)
	if err != nil {
		return BoardModel{}, err
	}

	formula, err := json.Marshal(dto.Formula)
	if err != nil {
		return BoardModel{}, err
	}

	endTime := sql.NullTime{
		Valid: dto.EndDate != nil,
	}

	if dto.EndDate != nil {
		endTime = sql.NullTime{
			Time:  *dto.EndDate,
			Valid: dto.EndDate != nil,
		}
	}

	return BoardModel{
		Id:         dto.Id,
		Name:       dto.Name,
		Columns:    columnsJson,
		Formula:    formula,
		StartDate:  dto.StartDate,
		EndDate:    endTime,
		LowestWins: dto.LowestWins,
	}, nil
}
