package cmd

import (
	"context"
	"errors"
	"github.com/google/uuid"
	player_domain "simpleforge/domain/player"
	"testing"
)

type updatePlayerRepoFake struct {
	got   player_domain.Player
	err   error
	calls int
}

func (f *updatePlayerRepoFake) UpdatePlayer(ctx context.Context, p player_domain.Player) (player_domain.Player, error) {
	f.calls++
	f.got = p
	return p, f.err
}

func TestUpdatePlayerCmdExecutePreservesIdentityAndUpdatesName(t *testing.T) {
	id := uuid.New()
	repo := &updatePlayerRepoFake{}
	out, err := NewUpdatePlayerCmd(repo).Execute(context.Background(), UpdatePlayerInput{Id: id, Name: "Grace"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if repo.calls != 1 || repo.got.Id().UUID() != id || repo.got.Name().String() != "Grace" {
		t.Fatalf("repo got = %+v", repo.got.Dto())
	}
	if out.Id != id || out.Name != "Grace" {
		t.Fatalf("output = %+v", out)
	}
}
func TestUpdatePlayerCmdExecuteDoesNotCallRepoForInvalidName(t *testing.T) {
	repo := &updatePlayerRepoFake{}
	_, err := NewUpdatePlayerCmd(repo).Execute(context.Background(), UpdatePlayerInput{Id: uuid.New(), Name: ""})
	if err == nil {
		t.Fatal("want error")
	}
	if repo.calls != 0 {
		t.Fatalf("repo calls = %d", repo.calls)
	}
}
func TestUpdatePlayerCmdExecutePropagatesRepoError(t *testing.T) {
	wantErr := errors.New("update failed")
	repo := &updatePlayerRepoFake{err: wantErr}
	_, err := NewUpdatePlayerCmd(repo).Execute(context.Background(), UpdatePlayerInput{Id: uuid.New(), Name: "Grace"})
	if !errors.Is(err, wantErr) {
		t.Fatalf("got %v want %v", err, wantErr)
	}
}
