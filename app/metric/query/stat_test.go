package query

import (
	"context"
	"errors"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"testing"
)

type statRepoFake struct {
	got   generic.Name
	ret   metric.Stat
	err   error
	calls int
}

func (f *statRepoFake) GetStatByName(ctx context.Context, name generic.Name) (metric.Stat, error) {
	f.calls++
	f.got = name
	return f.ret, f.err
}
func TestGetStatByNameQueryExecuteMapsRange(t *testing.T) {
	min, max := 1.0, 10.0
	stat, err := metric.NewStat(metric.NewStatDto{Name: "kills", MinValue: &min, MaxValue: &max})
	if err != nil {
		t.Fatal(err)
	}
	repo := &statRepoFake{ret: stat}
	out, err := NewGetStatByNameQuery(repo).Execute(context.Background(), GetStatByNameInput{Name: "kills"})
	if err != nil {
		t.Fatal(err)
	}
	if repo.calls != 1 || repo.got.String() != "kills" {
		t.Fatalf("repo args wrong")
	}
	if out.Name != "kills" || out.Min != 1 || out.Max != 10 {
		t.Fatalf("out=%+v", out)
	}
}
func TestGetStatByNameQueryExecutePropagatesRepoError(t *testing.T) {
	want := errors.New("missing")
	repo := &statRepoFake{err: want}
	_, err := NewGetStatByNameQuery(repo).Execute(context.Background(), GetStatByNameInput{Name: "kills"})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
