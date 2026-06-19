package localdispatch

import (
	"context"
	"errors"
	"testing"
)

type testEvent struct{ value string }

func (e testEvent) EventName() string { return "test.event" }

type otherEvent struct{}

func (e otherEvent) EventName() string { return "test.event" }

func TestDispatchRunsRegisteredHandlersInOrder(t *testing.T) {
	dispatcher := NewDispatcher()
	calls := []string{}

	Register(dispatcher, "test.event", func(ctx context.Context, event testEvent) error {
		calls = append(calls, "first:"+event.value)
		return nil
	})
	Register(dispatcher, "test.event", func(ctx context.Context, event testEvent) error {
		calls = append(calls, "second:"+event.value)
		return nil
	})

	if err := Dispatch(context.Background(), dispatcher, testEvent{value: "ok"}); err != nil {
		t.Fatalf("Dispatch() error = %v", err)
	}

	want := []string{"first:ok", "second:ok"}
	if len(calls) != len(want) {
		t.Fatalf("calls = %#v, want %#v", calls, want)
	}
	for i := range want {
		if calls[i] != want[i] {
			t.Fatalf("calls = %#v, want %#v", calls, want)
		}
	}
}

func TestDispatchStopsAtFirstHandlerError(t *testing.T) {
	dispatcher := NewDispatcher()
	wantErr := errors.New("boom")
	calledSecond := false

	Register(dispatcher, "test.event", func(ctx context.Context, event testEvent) error { return wantErr })
	Register(dispatcher, "test.event", func(ctx context.Context, event testEvent) error {
		calledSecond = true
		return nil
	})

	err := Dispatch(context.Background(), dispatcher, testEvent{})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Dispatch() error = %v, want %v", err, wantErr)
	}
	if calledSecond {
		t.Fatalf("second handler was called after first returned error")
	}
}

func TestDispatchReturnsWrongTypeErrorWhenEventNameMatchesButConcreteTypeDoesNot(t *testing.T) {
	dispatcher := NewDispatcher()
	Register(dispatcher, "test.event", func(ctx context.Context, event testEvent) error { return nil })

	err := Dispatch(context.Background(), dispatcher, otherEvent{})
	if err == nil {
		t.Fatalf("Dispatch() error = nil, want wrong type error")
	}
}

func TestDispatchWithNoListenersIsNoop(t *testing.T) {
	if err := Dispatch(context.Background(), NewDispatcher(), testEvent{}); err != nil {
		t.Fatalf("Dispatch() error = %v", err)
	}
}
