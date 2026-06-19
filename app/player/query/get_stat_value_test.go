package query

import (
	"context"
	"errors"
	"simpleforge/domain/generic"
	"simpleforge/domain/player"
	"testing"

	"github.com/google/uuid"
)

type getStatValueRepoFake struct {
	gotPlayer player.PlayerId
	gotName   generic.Name
	ret       player.StatValueDto
	err       error
	calls     int
}

func (f *getStatValueRepoFake) GetStatValue(ctx context.Context, p player.PlayerId, name generic.Name) (player.StatValueDto, error) {
	f.calls++
	f.gotPlayer = p
	f.gotName = name
	return f.ret, f.err
}
func TestGetStatValueQueryExecuteMapsStatValue(t *testing.T) {
	id := uuid.New()
	repo := &getStatValueRepoFake{ret: player.StatValueDto{PlayerId: id, Name: "kills", Value: 9}}
	out, err := NewGetStatValueQuery(repo).Execute(context.Background(), GetStatValueInput{PlayerId: id, StatName: "kills"})
	if err != nil {
		t.Fatal(err)
	}
	if repo.calls != 1 || repo.gotPlayer.UUID() != id || repo.gotName.String() != "kills" {
		t.Fatalf("repo args wrong")
	}
	if out.PlayerId != id || out.StatName != "kills" || out.Value != 9 {
		t.Fatalf("out=%+v", out)
	}
}
func TestGetStatValueQueryExecutePropagatesError(t *testing.T) {
	want := errors.New("missing")
	repo := &getStatValueRepoFake{err: want}
	_, err := NewGetStatValueQuery(repo).Execute(context.Background(), GetStatValueInput{PlayerId: uuid.New(), StatName: "kills"})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
