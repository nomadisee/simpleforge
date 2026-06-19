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
	ret   event.StatEventId
	err   error
	calls int
}

func (f *deleteStatEventRepoFake) DeleteStatEvent(ctx context.Context, id event.StatEventId) (event.StatEventId, error) {
	f.calls++
	f.got = id
	if f.ret.UUID() == uuid.Nil {
		return id, f.err
	}
	return f.ret, f.err
}

func TestDeleteStatEventCommandExecuteReturnsDeletedId(t *testing.T) {
	id := uuid.New()
	repo := &deleteStatEventRepoFake{}
	out, err := NewDeleteStatEventCommand(repo).Execute(context.Background(), DeleteStatEventInput{Id: id})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if repo.calls != 1 || repo.got.UUID() != id {
		t.Fatalf("repo got (%d,%s), want (1,%s)", repo.calls, repo.got.UUID(), id)
	}
	if out.Id != id {
		t.Fatalf("out.Id = %s, want %s", out.Id, id)
	}
}
func TestDeleteStatEventCommandExecutePropagatesRepoError(t *testing.T) {
	wantErr := errors.New("delete failed")
	repo := &deleteStatEventRepoFake{err: wantErr}
	_, err := NewDeleteStatEventCommand(repo).Execute(context.Background(), DeleteStatEventInput{Id: uuid.New()})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
}
