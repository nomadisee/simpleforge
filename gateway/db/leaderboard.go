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
	"github.com/jackc/pgx/v5"
)

type BoardModel struct {
	Id         uuid.UUID       `db:"id"`
	Disabeled  bool            `db:"disabled"`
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
	return LeaderboardDb{
		Db: db,
	}
}

func (db LeaderboardDb) UpsertBoard(ctx context.Context, dto leaderboard.BoardDto) (uuid.UUID, error) {
	query := `
	INSERT INTO {{leaderboard}}
		(id, disabled, name, columns, formula, start_date, end_date, lowest_wins)
	VALUES
		($1, $2, $3, $4, $5, $6, $7, $8)
	ON CONFLICT (name) WHERE deleted = false
	DO UPDATE SET
	    disabled = EXCLUDED.disabled,
		columns = EXCLUDED.columns,
		formula = EXCLUDED.formula,
		start_date = EXCLUDED.start_date,
		end_date = EXCLUDED.end_date,
		lowest_wins = EXCLUDED.lowest_wins
	RETURNING id
	`

	model, err := db.boardDtoToModel(dto)
	if err != nil {
		return uuid.UUID{}, err
	}

	id, err := localdb.QueryOne(
		ctx,
		db.Db,
		query,
		localdb.OneScanner[uuid.UUID],
		model.Id,
		model.Disabeled,
		model.Name,
		model.Columns,
		model.Formula,
		model.StartDate,
		model.EndDate,
		model.LowestWins,
	)

	return id, err
}

func (db LeaderboardDb) UpsertBoards(ctx context.Context, dtos []leaderboard.BoardDto) error {
	query := `
	INSERT INTO {{leaderboard}}
		(id, disabled, name, columns, formula, start_date, end_date, lowest_wins)
	VALUES
		($1, $2, $3, $4, $5, $6, $7, $8)
	ON CONFLICT (name) WHERE deleted = false
	DO UPDATE SET
	    disabled = EXCLUDED.disabled,
		columns = EXCLUDED.columns,
		formula = EXCLUDED.formula,
		start_date = EXCLUDED.start_date,
		end_date = EXCLUDED.end_date,
		lowest_wins = EXCLUDED.lowest_wins
	`

	return db.Db.Batch(ctx, func(batch *localdb.Batch) error {
		for _, dto := range dtos {
			model, err := db.boardDtoToModel(dto)
			if err != nil {
				return err
			}

			batch.Exec(
				query,
				model.Id,
				model.Disabeled,
				model.Name,
				model.Columns,
				model.Formula,
				model.StartDate,
				model.EndDate,
				model.LowestWins,
			)
		}

		return nil
	})
}

func (db LeaderboardDb) GetBoard(ctx context.Context, name string) (leaderboard.BoardDto, error) {
	query := `
	SELECT lb.id, lb.disabled, lb.name, lb.columns, lb.formula, lb.start_date, lb.end_date, lb.lowest_wins
	FROM {{leaderboard}} lb
	WHERE lb.name = $1
	AND lb.deleted = false
	`

	model, err := localdb.QueryOne(
		ctx,
		db.Db,
		query,
		func(row pgx.CollectableRow) (BoardModel, error) {
			var model BoardModel
			err := row.Scan(
				&model.Id,
				&model.Disabeled,
				&model.Name,
				&model.Columns,
				&model.Formula,
				&model.StartDate,
				&model.EndDate,
				&model.LowestWins,
			)
			return model, err
		},
		name,
	)
	if err != nil {
		return leaderboard.BoardDto{}, err
	}

	return db.boardModelToDto(model)
}

func (db LeaderboardDb) GetBoards(ctx context.Context) ([]leaderboard.BoardDto, error) {
	query := `
	SELECT lb.id, lb.disabled, lb.name, lb.columns, lb.formula, lb.start_date, lb.end_date, lb.lowest_wins
	FROM {{leaderboard}} lb
	WHERE lb.deleted = false
	ORDER BY lb.name
	`

	models, err := localdb.Query(
		ctx,
		db.Db,
		query,
		func(row pgx.CollectableRow) (BoardModel, error) {
			var model BoardModel
			err := row.Scan(
				&model.Id,
				&model.Disabeled,
				&model.Name,
				&model.Columns,
				&model.Formula,
				&model.StartDate,
				&model.EndDate,
				&model.LowestWins,
			)
			return model, err
		},
	)
	if err != nil {
		return nil, err
	}

	dtos := make([]leaderboard.BoardDto, 0, len(models))
	for _, model := range models {
		dto, err := db.boardModelToDto(model)
		if err != nil {
			return nil, err
		}

		dtos = append(dtos, dto)
	}

	return dtos, nil
}

func (db LeaderboardDb) DeleteBoard(ctx context.Context, name string) (uuid.UUID, error) {
	query := `
		UPDATE {{leaderboard}} lb
		SET deleted = true,
			deleted_at = NOW()
		WHERE lb.name = $1
		AND lb.deleted = false
		RETURNING id
	`

	return localdb.QueryOne(
		ctx,
		db.Db,
		query,
		localdb.OneScanner[uuid.UUID],
		name,
	)
}

func (db LeaderboardDb) boardModelToDto(model BoardModel) (leaderboard.BoardDto, error) {
	var columns []leaderboard.ColumnDto
	if err := json.Unmarshal(model.Columns, &columns); err != nil {
		return leaderboard.BoardDto{}, err
	}

	var formula ranking.FormulaDto
	if err := json.Unmarshal(model.Formula, &formula); err != nil {
		return leaderboard.BoardDto{}, err
	}

	var endDate *time.Time
	if model.EndDate.Valid {
		endDate = &model.EndDate.Time
	}

	return leaderboard.BoardDto{
		Id:         model.Id,
		Disabled:   model.Disabeled,
		Name:       model.Name,
		Columns:    columns,
		Formula:    formula,
		StartDate:  model.StartDate,
		EndDate:    endDate,
		LowestWins: model.LowestWins,
	}, nil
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
		Disabeled:  dto.Disabled,
		Name:       dto.Name,
		Columns:    columnsJson,
		Formula:    formula,
		StartDate:  dto.StartDate,
		EndDate:    endTime,
		LowestWins: dto.LowestWins,
	}, nil
}
