package cmd

import (
	"context"
	"errors"
	"simpleforge/domain/leaderboard"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localtest"
	"testing"
	"time"
)

type upsertBoardStatsRepoFake struct {
	stats []metric.Stat
	err   error
	calls int
}

func (f *upsertBoardStatsRepoFake) GetStats(ctx context.Context) ([]metric.Stat, error) {
	f.calls++
	return f.stats, f.err
}

type upsertBoardAttributesRepoFake struct {
	attributes []metric.Attribute
	err        error
	calls      int
}

func (f *upsertBoardAttributesRepoFake) GetAttributes(ctx context.Context) ([]metric.Attribute, error) {
	f.calls++
	return f.attributes, f.err
}

type upsertBoardRepoFake struct {
	got   leaderboard.Board
	err   error
	calls int
}

func (f *upsertBoardRepoFake) UpsertBoard(ctx context.Context, b leaderboard.Board) (leaderboard.Board, error) {
	f.calls++
	f.got = b
	return b, f.err
}
func boardTestStat(t *testing.T) metric.Stat {
	t.Helper()
	stat, err := metric.NewStat(metric.NewStatDto{Name: "kills"})
	if err != nil {
		t.Fatal(err)
	}
	return stat
}
func boardTestAttribute(t *testing.T) metric.Attribute {
	t.Helper()
	attr, err := metric.NewAttribute(metric.AttributeDto{Name: "class", Options: []metric.AttributeOptionDto{{Name: "mage", Ordering: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	return attr
}
func TestCreateBoardCmdExecuteBuildsBoardFromKnownMetrics(t *testing.T) {
	stat := boardTestStat(t)
	attr := boardTestAttribute(t)
	statsRepo := &upsertBoardStatsRepoFake{stats: []metric.Stat{stat}}
	attrsRepo := &upsertBoardAttributesRepoFake{attributes: []metric.Attribute{attr}}
	boardRepo := &upsertBoardRepoFake{}
	end := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	op := "add"
	c := 1.0
	out, err := NewUpsertBoardCmd(statsRepo, attrsRepo, boardRepo).Execute(localtest.TxContext(t), CreateBoardInput{Name: "daily", Columns: []CreateBoardColumnInput{{Type: "stat", Name: "kills"}, {Type: "attribute", Name: "class"}}, Formula: CreateBoardFormulaInput{Root: CreateBoardExpressionInput{Operator: &op, Args: []CreateBoardExpressionInput{{Stat: strptr("kills")}, {Constant: &c}}}}, StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), EndDate: &end, LowestWins: true})
	if err != nil {
		t.Fatal(err)
	}
	if statsRepo.calls != 1 || attrsRepo.calls != 1 || boardRepo.calls != 1 {
		t.Fatalf("repo calls stats=%d attrs=%d board=%d", statsRepo.calls, attrsRepo.calls, boardRepo.calls)
	}
	if boardRepo.got.Name().String() != "daily" || len(boardRepo.got.Columns()) != 2 {
		t.Fatalf("board=%+v", boardRepo.got.Dto())
	}
	if out.Name != "daily" || len(out.Columns) != 2 || out.Formula.Root.Operator == nil || *out.Formula.Root.Operator != "add" || !out.LowestWins {
		t.Fatalf("out=%+v", out)
	}
}
func TestCreateBoardCmdExecuteRejectsUnknownColumnBeforeUpsert(t *testing.T) {
	stat := boardTestStat(t)
	boardRepo := &upsertBoardRepoFake{}
	_, err := NewUpsertBoardCmd(&upsertBoardStatsRepoFake{stats: []metric.Stat{stat}}, &upsertBoardAttributesRepoFake{}, boardRepo).Execute(localtest.TxContext(t), CreateBoardInput{Name: "daily", Columns: []CreateBoardColumnInput{{Type: "attribute", Name: "class"}}, Formula: CreateBoardFormulaInput{Root: CreateBoardExpressionInput{Stat: strptr("kills")}}, StartDate: time.Now()})
	if err == nil {
		t.Fatal("want validation")
	}
	if boardRepo.calls != 0 {
		t.Fatalf("board repo calls=%d", boardRepo.calls)
	}
}
func TestCreateBoardCmdExecutePropagatesStatsRepoError(t *testing.T) {
	want := errors.New("stats failed")
	boardRepo := &upsertBoardRepoFake{}
	_, err := NewUpsertBoardCmd(&upsertBoardStatsRepoFake{err: want}, &upsertBoardAttributesRepoFake{}, boardRepo).Execute(localtest.TxContext(t), CreateBoardInput{Name: "daily"})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
	if boardRepo.calls != 0 {
		t.Fatalf("board repo calls=%d", boardRepo.calls)
	}
}
func strptr(s string) *string { return &s }
