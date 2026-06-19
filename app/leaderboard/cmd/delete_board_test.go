package cmd

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"simpleforge/domain/generic"
	"simpleforge/domain/leaderboard"
	"testing"
)

type deleteBoardRepoFake struct {
	got   generic.Name
	id    leaderboard.BoardID
	err   error
	calls int
}

func (f *deleteBoardRepoFake) DeleteBoard(ctx context.Context, name generic.Name) (leaderboard.BoardID, error) {
	f.calls++
	f.got = name
	return f.id, f.err
}
func TestDeleteBoardCmdExecuteReturnsDeletedBoardIdentity(t *testing.T) {
	id := uuid.New()
	repo := &deleteBoardRepoFake{id: leaderboard.BoardID(id)}
	out, err := NewDeleteBoardCmd(repo).Execute(context.Background(), DeleteBoardInput{Name: "daily"})
	if err != nil {
		t.Fatal(err)
	}
	if repo.calls != 1 || repo.got.String() != "daily" {
		t.Fatalf("repo args wrong")
	}
	if out.Id != id || out.Name != "daily" {
		t.Fatalf("out=%+v", out)
	}
}
func TestDeleteBoardCmdExecutePropagatesRepoError(t *testing.T) {
	want := errors.New("delete failed")
	repo := &deleteBoardRepoFake{err: want}
	_, err := NewDeleteBoardCmd(repo).Execute(context.Background(), DeleteBoardInput{Name: "daily"})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
