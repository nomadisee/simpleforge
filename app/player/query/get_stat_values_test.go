package query

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"simpleforge/domain/player"
	"testing"
)

type getStatValuesRepoFake struct {
	got   player.PlayerId
	ret   []player.StatValueDto
	err   error
	calls int
}

func (f *getStatValuesRepoFake) GetStatValues(ctx context.Context, p player.PlayerId) ([]player.StatValueDto, error) {
	f.calls++
	f.got = p
	return f.ret, f.err
}
func TestGetStatValuesQueryExecuteMapsAllValues(t *testing.T) {
	id := uuid.New()
	repo := &getStatValuesRepoFake{ret: []player.StatValueDto{{PlayerId: id, Name: "kills", Value: 2}, {PlayerId: id, Name: "deaths", Value: 1}}}
	out, err := NewGetStatValuesQuery(repo).Execute(context.Background(), GetStatValuesInput{PlayerId: id})
	if err != nil {
		t.Fatal(err)
	}
	if repo.calls != 1 || repo.got.UUID() != id {
		t.Fatalf("repo args wrong")
	}
	if len(out.Values) != 2 || out.Values[0].Name != "kills" || out.Values[1].Value != 1 {
		t.Fatalf("out=%+v", out)
	}
}
func TestGetStatValuesQueryExecutePropagatesError(t *testing.T) {
	want := errors.New("failed")
	repo := &getStatValuesRepoFake{err: want}
	_, err := NewGetStatValuesQuery(repo).Execute(context.Background(), GetStatValuesInput{PlayerId: uuid.New()})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
