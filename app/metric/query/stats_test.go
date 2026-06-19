package query

import (
	"context"
	"errors"
	"simpleforge/domain/metric"
	"testing"
)

type statsRepoFake struct {
	ret   []metric.Stat
	err   error
	calls int
}

func (f *statsRepoFake) GetStats(ctx context.Context) ([]metric.Stat, error) {
	f.calls++
	return f.ret, f.err
}
func TestStatsQueryExecuteMapsStats(t *testing.T) {
	stat, err := metric.NewStat(metric.NewStatDto{Name: "kills"})
	if err != nil {
		t.Fatal(err)
	}
	repo := &statsRepoFake{ret: []metric.Stat{stat}}
	out, err := NewStatsQuery(repo).Execute(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if repo.calls != 1 {
		t.Fatalf("repo calls=%d", repo.calls)
	}
	if len(out.Stats) != 1 || out.Stats[0].Name != "kills" {
		t.Fatalf("out=%+v", out)
	}
}
func TestStatsQueryExecutePropagatesRepoError(t *testing.T) {
	want := errors.New("failed")
	repo := &statsRepoFake{err: want}
	_, err := NewStatsQuery(repo).Execute(context.Background())
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
