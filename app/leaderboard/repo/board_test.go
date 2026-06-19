package repo

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"simpleforge/domain/generic"
	"simpleforge/domain/leaderboard"
	"simpleforge/domain/metric"
	"simpleforge/domain/ranking"
	"testing"
	"time"
)

type boardDbFake struct {
	upsertId uuid.UUID
	got      leaderboard.BoardDto
	gotMany  []leaderboard.BoardDto
	byName   leaderboard.BoardDto
	boards   []leaderboard.BoardDto
	deleted  uuid.UUID
	err      error
	gotName  string
	calls    map[string]int
}

func (f *boardDbFake) inc(k string) {
	if f.calls == nil {
		f.calls = map[string]int{}
	}
	f.calls[k]++
}
func (f *boardDbFake) UpsertBoard(ctx context.Context, dto leaderboard.BoardDto) (uuid.UUID, error) {
	f.inc("UpsertBoard")
	f.got = dto
	return f.upsertId, f.err
}
func (f *boardDbFake) UpsertBoards(ctx context.Context, dtos []leaderboard.BoardDto) error {
	f.inc("UpsertBoards")
	f.gotMany = dtos
	return f.err
}
func (f *boardDbFake) GetBoard(ctx context.Context, name string) (leaderboard.BoardDto, error) {
	f.inc("GetBoard")
	f.gotName = name
	return f.byName, f.err
}
func (f *boardDbFake) GetBoards(ctx context.Context) ([]leaderboard.BoardDto, error) {
	f.inc("GetBoards")
	return f.boards, f.err
}
func (f *boardDbFake) DeleteBoard(ctx context.Context, name string) (uuid.UUID, error) {
	f.inc("DeleteBoard")
	f.gotName = name
	return f.deleted, f.err
}
func boardDto(name string) leaderboard.BoardDto {
	stat := "kills"
	return leaderboard.BoardDto{Id: uuid.New(), Name: name, Columns: []leaderboard.ColumnDto{{MetricType: metric.StatMetric.String(), Name: "kills"}}, Formula: ranking.FormulaDto{Root: ranking.ExpressionDto{Stat: &stat}}, StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
}
func boardDomain(t *testing.T, name string) leaderboard.Board {
	b := leaderboard.ReconstituteBoard(boardDto(name))
	return b
}
func TestBoardRepoUpsertBoardSetsPersistedIdOnReturnedBoard(t *testing.T) {
	newId := uuid.New()
	b := boardDomain(t, "daily")
	db := &boardDbFake{upsertId: newId}
	got, err := NewBoardRepo(db).UpsertBoard(context.Background(), b)
	if err != nil {
		t.Fatal(err)
	}
	if db.calls["UpsertBoard"] != 1 || db.got.Name != "daily" {
		t.Fatalf("db got=%+v calls=%v", db.got, db.calls)
	}
	if got.Id().UUID() != newId {
		t.Fatalf("id=%s want %s", got.Id().UUID(), newId)
	}
}
func TestBoardRepoGetBoardReconstitutesBoard(t *testing.T) {
	dto := boardDto("daily")
	db := &boardDbFake{byName: dto}
	got, err := NewBoardRepo(db).GetBoard(context.Background(), generic.Name("daily"))
	if err != nil {
		t.Fatal(err)
	}
	if db.gotName != "daily" || got.Name().String() != "daily" || got.Id().UUID() != dto.Id {
		t.Fatalf("got=%+v", got.Dto())
	}
}
func TestBoardRepoGetBoardsReconstitutesAllBoards(t *testing.T) {
	db := &boardDbFake{boards: []leaderboard.BoardDto{boardDto("daily"), boardDto("weekly")}}
	got, err := NewBoardRepo(db).GetBoards(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1].Name().String() != "weekly" {
		t.Fatalf("got=%+v", got)
	}
}
func TestBoardRepoDeleteBoardReturnsDeletedId(t *testing.T) {
	id := uuid.New()
	db := &boardDbFake{deleted: id}
	got, err := NewBoardRepo(db).DeleteBoard(context.Background(), generic.Name("daily"))
	if err != nil {
		t.Fatal(err)
	}
	if db.gotName != "daily" || got.UUID() != id {
		t.Fatalf("got=%s", got.UUID())
	}
}
func TestBoardRepoPropagatesDbError(t *testing.T) {
	want := errors.New("db failed")
	db := &boardDbFake{err: want}
	_, err := NewBoardRepo(db).GetBoard(context.Background(), generic.Name("daily"))
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
