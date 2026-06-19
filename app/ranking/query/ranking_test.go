package query

import (
	"context"
	"errors"
	"simpleforge/domain/filter"
	"simpleforge/domain/generic"
	"simpleforge/domain/leaderboard"
	"simpleforge/locallib/localtest"
	"testing"

	"github.com/google/uuid"
)

type rankingBoardRepoFake struct {
	got   generic.Name
	board leaderboard.Board
	err   error
	calls int
}

func (f *rankingBoardRepoFake) GetBoard(ctx context.Context, name generic.Name) (leaderboard.Board, error) {
	f.calls++
	f.got = name
	return f.board, f.err
}

type rankingsRepoFake struct {
	gotBoard  leaderboard.Board
	gotFilter *filter.Filter
	rows      []leaderboard.RankingDto
	err       error
	calls     int
}

func (f *rankingsRepoFake) GetRankings(ctx context.Context, b leaderboard.Board, flt *filter.Filter) ([]leaderboard.RankingDto, error) {
	f.calls++
	f.gotBoard = b
	f.gotFilter = flt
	return f.rows, f.err
}
func TestGetRankingsQueryExecuteBuildsFilterAndMapsRankings(t *testing.T) {
	playerId := uuid.New()
	min, max := 1.0, 10.0
	pct := 50
	rankingsRepo := &rankingsRepoFake{rows: []leaderboard.RankingDto{{Rank: 1, PlayerCount: 2, PlayerId: playerId, PlayerName: "Ada", RankScore: 9, Columns: []leaderboard.RankingColumnDto{{ColumnType: "stat", Name: "kills", Value: 9.0}}}}}
	boardRepo := &rankingBoardRepoFake{}
	out, err := NewGetRankingsQuery(boardRepo, rankingsRepo).Execute(localtest.TxContext(t), GetRankingsInput{Name: "daily", Filter: &GetRankingsFilterInput{AttributeFilters: [][]GetRankingsAttributeFilterInput{{{Name: "class", OptionName: "mage"}, {Name: "class", OptionName: "rogue"}}}, StatFilters: []GetRankingsStatFilterInput{{Name: "kills", Min: &min, Max: &max}}, Pagination: &GetRankingsPaginationInput{Limit: 10, Offset: 20}, Percentile: &pct}})
	if err != nil {
		t.Fatal(err)
	}
	if boardRepo.calls != 1 || boardRepo.got.String() != "daily" || rankingsRepo.calls != 1 {
		t.Fatalf("repo calls wrong")
	}
	flt := rankingsRepo.gotFilter
	if flt == nil || len(flt.AttributeFilters) != 1 || len(flt.AttributeFilters[0]) != 2 || flt.AttributeFilters[0][0].OptionName != "mage" {
		t.Fatalf("attribute filter=%+v", flt)
	}
	if len(flt.StatFilters) != 1 || flt.StatFilters[0].Name != "kills" || flt.StatFilters[0].Min != &min || flt.StatFilters[0].Max != &max {
		t.Fatalf("stat filter=%+v", flt.StatFilters)
	}
	if flt.Pagination == nil || flt.Pagination.Limit() != 10 || flt.Pagination.Offset() != 20 {
		t.Fatalf("pagination=%+v", flt.Pagination)
	}
	if flt.Percentile == nil || flt.Percentile.Value() != 50 {
		t.Fatalf("percentile=%+v", flt.Percentile)
	}
	if len(out.Rankings) != 1 || out.Rankings[0].PlayerId != playerId || out.Rankings[0].Columns[0].Name != "kills" {
		t.Fatalf("out=%+v", out)
	}
}
func TestGetRankingsQueryExecutePassesNilFilterWhenNoFilterProvided(t *testing.T) {
	rankingsRepo := &rankingsRepoFake{}
	_, err := NewGetRankingsQuery(&rankingBoardRepoFake{}, rankingsRepo).Execute(localtest.TxContext(t), GetRankingsInput{Name: "daily"})
	if err != nil {
		t.Fatal(err)
	}
	if rankingsRepo.gotFilter != nil {
		t.Fatalf("filter=%+v, want nil", rankingsRepo.gotFilter)
	}
}
func TestGetRankingsQueryExecuteRejectsInvalidPaginationBeforeRepoCalls(t *testing.T) {
	boardRepo := &rankingBoardRepoFake{}
	rankingsRepo := &rankingsRepoFake{}
	_, err := NewGetRankingsQuery(boardRepo, rankingsRepo).Execute(localtest.TxContext(t), GetRankingsInput{Name: "daily", Filter: &GetRankingsFilterInput{Pagination: &GetRankingsPaginationInput{Limit: 0, Offset: 0}}})
	if err == nil {
		t.Fatal("want validation")
	}
	if boardRepo.calls != 0 || rankingsRepo.calls != 0 {
		t.Fatalf("repo calls board=%d rankings=%d", boardRepo.calls, rankingsRepo.calls)
	}
}
func TestGetRankingsQueryExecutePropagatesBoardLookupError(t *testing.T) {
	want := errors.New("board missing")
	rankingsRepo := &rankingsRepoFake{}
	_, err := NewGetRankingsQuery(&rankingBoardRepoFake{err: want}, rankingsRepo).Execute(localtest.TxContext(t), GetRankingsInput{Name: "daily"})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
	if rankingsRepo.calls != 0 {
		t.Fatalf("rankings calls=%d", rankingsRepo.calls)
	}
}
