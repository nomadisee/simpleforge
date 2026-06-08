package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"simpleforge/domain/leaderboard"
	"simpleforge/domain/ranking"
	"simpleforge/locallib/localdb"
	"time"

	"github.com/google/uuid"
)

type BoardModel struct {
	Id                uuid.UUID       `db:"id"`
	Name              string          `db:"name"`
	Columns           json.RawMessage `db:"columns"`
	Formula           json.RawMessage `db:"formula"`
	RankingAttributes json.RawMessage `db:"ranking_attributes"`
	StartDate         time.Time       `db:"start_date"`
	EndDate           sql.NullTime    `db:"end_date"`
	HighestWins       bool            `db:"highest_wins"`
}

type LeaderBoardDb struct {
	Db *localdb.DB
}

func NewLeaderBoardDb(db *localdb.DB) AttributeDb {
	return AttributeDb{Db: db}
}

func (db LeaderBoardDb) InsertBoard(ctx context.Context, dto leaderboard.BoardDto) error {
	query := `
	INSERT INTO {{leaderboard}} (id, name, columns, formula, ranking_attributes, start_date, end_date, highest_wins)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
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
		model.RankingAttributes,
		model.StartDate,
		model.EndDate,
		model.HighestWins,
	)

	return err
}

func (db LeaderBoardDb) boardDtoToModel(dto leaderboard.BoardDto) (BoardModel, error) {
	columnsJson, err := json.Marshal(dto.Columns)
	if err != nil {
		return BoardModel{}, err
	}

	formula, err := json.Marshal(dto.Formula)
	if err != nil {
		return BoardModel{}, err
	}

	rankingAttributes, err := json.Marshal(dto.RankingAttributes)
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
		Id:                dto.Id,
		Name:              dto.Name,
		Columns:           columnsJson,
		Formula:           formula,
		RankingAttributes: rankingAttributes,
		StartDate:         dto.StartDate,
		EndDate:           endTime,
		HighestWins:       dto.RankingOrder == ranking.HighestWins.String(),
	}, nil
}
