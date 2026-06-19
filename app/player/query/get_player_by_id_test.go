package query

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"simpleforge/domain/player"
	"testing"
)

type getPlayerRepoFake struct {
	got   player.PlayerId
	ret   player.Player
	err   error
	calls int
}

func (f *getPlayerRepoFake) GetPlayerById(ctx context.Context, id player.PlayerId) (player.Player, error) {
	f.calls++
	f.got = id
	return f.ret, f.err
}
func TestGetPlayerByIdQueryExecuteMapsPlayer(t *testing.T) {
	id := uuid.New()
	p := player.ReconstitutePlayer(player.PlayerDto{Id: id, Name: "Ada"})
	repo := &getPlayerRepoFake{ret: p}
	out, err := NewGetPlayerByIdQuery(repo).Execute(context.Background(), GetPlayerByIdInput{Id: id})
	if err != nil {
		t.Fatal(err)
	}
	if repo.calls != 1 || repo.got.UUID() != id {
		t.Fatalf("repo args wrong")
	}
	if out.Id != id || out.Name != "Ada" {
		t.Fatalf("out=%+v", out)
	}
}
func TestGetPlayerByIdQueryExecutePropagatesError(t *testing.T) {
	want := errors.New("missing")
	repo := &getPlayerRepoFake{err: want}
	_, err := NewGetPlayerByIdQuery(repo).Execute(context.Background(), GetPlayerByIdInput{Id: uuid.New()})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
