package cmd

import (
	"context"
	"errors"
	"github.com/google/uuid"
	player_domain "simpleforge/domain/player"
	"testing"
)

type deletePlayerRepoFake struct {
	got   player_domain.PlayerId
	err   error
	calls int
}

func (f *deletePlayerRepoFake) DeletePlayer(ctx context.Context, id player_domain.PlayerId) (player_domain.PlayerId, error) {
	f.calls++
	f.got = id
	return id, f.err
}
func TestDeletePlayerCmdExecuteReturnsDeletedId(t *testing.T) {
	id := uuid.New()
	repo := &deletePlayerRepoFake{}
	out, err := NewDeletePlayerCmd(repo).Execute(context.Background(), DeletePlayerInput{Id: id})
	if err != nil {
		t.Fatal(err)
	}
	if repo.calls != 1 || repo.got.UUID() != id {
		t.Fatalf("repo got wrong id")
	}
	if out.Id != id {
		t.Fatalf("out=%+v", out)
	}
}
func TestDeletePlayerCmdExecutePropagatesError(t *testing.T) {
	want := errors.New("delete failed")
	repo := &deletePlayerRepoFake{err: want}
	_, err := NewDeletePlayerCmd(repo).Execute(context.Background(), DeletePlayerInput{Id: uuid.New()})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
