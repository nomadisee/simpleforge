package cmd

import (
	"context"
	"errors"
	player_domain "simpleforge/domain/player"
	"testing"
)

type createPlayerRepoFake struct {
	got   player_domain.Player
	ret   player_domain.Player
	err   error
	calls int
}

func (f *createPlayerRepoFake) CreatePlayer(ctx context.Context, p player_domain.Player) (player_domain.Player, error) {
	f.calls++
	f.got = p
	if f.ret.Dto().Name != "" {
		return f.ret, f.err
	}
	return p, f.err
}

func TestCreatePlayerCmdExecuteCreatesNamedPlayer(t *testing.T) {
	repo := &createPlayerRepoFake{}
	out, err := NewCreatePlayerCmd(repo).Execute(context.Background(), CreatePlayerInput{Name: "Ada"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if repo.calls != 1 || repo.got.Name().String() != "Ada" {
		t.Fatalf("repo got (%d,%q)", repo.calls, repo.got.Name())
	}
	if out.Name != "Ada" || out.Id == repo.got.Id().UUID() && out.Id.String() == "" {
		t.Fatalf("output = %+v", out)
	}
}
func TestCreatePlayerCmdExecuteDoesNotCallRepoForInvalidName(t *testing.T) {
	repo := &createPlayerRepoFake{}
	_, err := NewCreatePlayerCmd(repo).Execute(context.Background(), CreatePlayerInput{Name: "   "})
	if err == nil {
		t.Fatalf("Execute() error = nil, want validation")
	}
	if repo.calls != 0 {
		t.Fatalf("repo calls = %d, want 0", repo.calls)
	}
}
func TestCreatePlayerCmdExecutePropagatesRepoError(t *testing.T) {
	wantErr := errors.New("insert failed")
	repo := &createPlayerRepoFake{err: wantErr}
	_, err := NewCreatePlayerCmd(repo).Execute(context.Background(), CreatePlayerInput{Name: "Ada"})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
}
