package query

import (
	"context"
	"errors"
	"simpleforge/domain/generic"
	"simpleforge/domain/leaderboard"
	"simpleforge/domain/metric"
	"simpleforge/domain/ranking"
	"testing"
	"time"

	"github.com/google/uuid"
)

type boardRepoFake struct {
	got   generic.Name
	ret   leaderboard.Board
	err   error
	calls int
}

func (f *boardRepoFake) GetBoard(ctx context.Context, name generic.Name) (leaderboard.Board, error) {
	f.calls++
	f.got = name
	return f.ret, f.err
}
func queryBoard() leaderboard.Board {
	stat := "kills"
	op := ranking.OperatorDto("add")
	c := 1.0
	end := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	sumAggregator := ranking.SumAggregator
	return leaderboard.ReconstituteBoard(
		leaderboard.BoardDto{
			Id:       uuid.New(),
			Disabled: true,
			Name:     "daily",
			Columns: []leaderboard.ColumnDto{
				{Metric: metric.MetricDto{
					MetricType: metric.StatMetric.String(),
					Name:       "kills",
				},
					Label:      "Kills",
					Aggregator: ,
				}
				{MetricType: metric.StatMetric.String(),
					Name: "kills"},
				{MetricType: metric.AttributeMetric.String(),
					Name: "class"}},
			Formula: ranking.FormulaDto{Root: ranking.ExpressionDto{Operator: &op,
				Args: []ranking.ExpressionDto{{Stat: &stat},
					{Constant: &c}}}},
			StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), EndDate: &end, LowestWins: true})
}
func TestGetBoardQueryExecuteMapsBoardShape(t *testing.T) {
	board := queryBoard()
	repo := &boardRepoFake{ret: board}
	out, err := NewGetBoardQuery(repo).Execute(context.Background(), GetBoardInput{Name: "daily"})
	if err != nil {
		t.Fatal(err)
	}
	if repo.calls != 1 || repo.got.String() != "daily" {
		t.Fatalf("repo args wrong")
	}
	if out.Id != board.Id().UUID() || !out.Disabled || out.Name != "daily" || !out.LowestWins || out.EndDate == nil {
		t.Fatalf("out=%+v", out)
	}
	if len(out.Columns) != 2 || out.Columns[0].ColumnType != "stat" || out.Columns[1].Name != "class" {
		t.Fatalf("columns=%+v", out.Columns)
	}
	if out.Formula.Root.Operator == nil || *out.Formula.Root.Operator != "add" || len(out.Formula.Root.Args) != 2 || out.Formula.Root.Args[0].Stat == nil || *out.Formula.Root.Args[0].Stat != "kills" || out.Formula.Root.Args[1].Constant == nil || *out.Formula.Root.Args[1].Constant != 1 {
		t.Fatalf("formula=%+v", out.Formula)
	}
}
func TestGetBoardQueryExecutePropagatesRepoError(t *testing.T) {
	want := errors.New("missing")
	repo := &boardRepoFake{err: want}
	_, err := NewGetBoardQuery(repo).Execute(context.Background(), GetBoardInput{Name: "daily"})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
