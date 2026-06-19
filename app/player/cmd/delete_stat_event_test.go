package cmd

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"simpleforge/domain/event"
	"testing"
)

type deleteStatEventRepoFake struct {
	got   event.StatEventId
	err   error
	calls int
}

func (f *deleteStatEventRepoFake) DeleteStatEvent(ctx context.Context, id event.StatEventId) (event.StatEventId, error) {
	f.calls++
	f.got = id
	return id, f.err
}
func TestDeleteStatEventCmdExecuteReturnsDeletedId(t *testing.T) {
	id := uuid.New()
	repo := &deleteStatEventRepoFake{}
	out, err := NewDeleteStatEventCmd(repo).Execute(context.Background(), DeleteStatEventInput{Id: id})
	if err != nil {
		t.Fatal(err)
	}
	if repo.calls != 1 || repo.got.UUID() != id {
		t.Fatalf("repo args wrong")
	}
	if out.Id != id {
		t.Fatalf("out=%+v", out)
	}
}
func TestDeleteStatEventCmdExecutePropagatesError(t *testing.T) {
	want := errors.New("delete failed")
	repo := &deleteStatEventRepoFake{err: want}
	_, err := NewDeleteStatEventCmd(repo).Execute(context.Background(), DeleteStatEventInput{Id: uuid.New()})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
