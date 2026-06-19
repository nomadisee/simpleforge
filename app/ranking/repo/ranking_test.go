package repo

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"simpleforge/domain/filter"
	"simpleforge/domain/leaderboard"
	"testing"
)

type rankingDbFake struct {
	gotBoard  leaderboard.Board
	gotFilter *filter.Filter
	rows      []leaderboard.RankingDto
	err       error
	calls     int
}

func (f *rankingDbFake) GetRankings(ctx context.Context, b leaderboard.Board, flt *filter.Filter) ([]leaderboard.RankingDto, error) {
	f.calls++
	f.gotBoard = b
	f.gotFilter = flt
	return f.rows, f.err
}
func TestRankingRepoGetRankingsDelegatesToDb(t *testing.T) {
	flt := &filter.Filter{}
	db := &rankingDbFake{rows: []leaderboard.RankingDto{{PlayerId: uuid.New(), PlayerName: "Ada", Rank: 1}}}
	got, err := NewRankingQueryRepo(db).GetRankings(context.Background(), leaderboard.Board{}, flt)
	if err != nil {
		t.Fatal(err)
	}
	if db.calls != 1 || db.gotFilter != flt {
		t.Fatalf("db args wrong")
	}
	if len(got) != 1 || got[0].PlayerName != "Ada" {
		t.Fatalf("got=%+v", got)
	}
}
func TestRankingRepoGetRankingsPropagatesDbError(t *testing.T) {
	want := errors.New("db failed")
	db := &rankingDbFake{err: want}
	_, err := NewRankingQueryRepo(db).GetRankings(context.Background(), leaderboard.Board{}, nil)
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
