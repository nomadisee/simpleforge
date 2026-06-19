package cmd

import (
	"context"
	"errors"
	"simpleforge/locallib/localtest"
	"testing"

	"simpleforge/domain/event"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"

	"github.com/google/uuid"
)

type createStatEventStatRepoFake struct {
	stat    metric.Stat
	err     error
	gotName generic.Name
	calls   int
}

func (f *createStatEventStatRepoFake) GetStatByName(ctx context.Context, name generic.Name) (metric.Stat, error) {
	f.calls++
	f.gotName = name
	return f.stat, f.err
}

type createStatEventRepoFake struct {
	err   error
	got   event.StatEvent
	calls int
}

func (f *createStatEventRepoFake) InsertStatEvent(ctx context.Context, e event.StatEvent) (event.StatEvent, error) {
	f.calls++
	f.got = e
	return e, f.err
}

func TestCreateStatEventCmdExecuteCreatesEventForNamedStat(t *testing.T) {
	stat, err := metric.NewStat(metric.NewStatDto{Name: "kills"})
	if err != nil {
		t.Fatal(err)
	}
	statRepo := &createStatEventStatRepoFake{stat: stat}
	eventRepo := &createStatEventRepoFake{}
	playerId := uuid.New()

	out, err := NewCreateStatEventCmd(statRepo, eventRepo).Execute(localtest.TxContext(t), CreateStatEventInput{PlayerId: playerId, StatName: "kills", Value: 7})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if statRepo.calls != 1 || statRepo.gotName.String() != "kills" {
		t.Fatalf("stat lookup = (%d,%q), want (1,kills)", statRepo.calls, statRepo.gotName)
	}
	if eventRepo.calls != 1 {
		t.Fatalf("insert calls = %d, want 1", eventRepo.calls)
	}
	if out.PlayerId != playerId || out.StatName != "kills" || out.Value != 7 {
		t.Fatalf("output = %+v", out)
	}
	if out.Id == uuid.Nil {
		t.Fatalf("output id is nil")
	}
}

func TestCreateStatEventCmdExecuteDoesNotInsertWhenStatLookupFails(t *testing.T) {
	wantErr := errors.New("stat lookup failed")
	statRepo := &createStatEventStatRepoFake{err: wantErr}
	eventRepo := &createStatEventRepoFake{}
	_, err := NewCreateStatEventCmd(statRepo, eventRepo).Execute(localtest.TxContext(t), CreateStatEventInput{PlayerId: uuid.New(), StatName: "kills", Value: 1})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if eventRepo.calls != 0 {
		t.Fatalf("insert calls = %d, want 0", eventRepo.calls)
	}
}

func TestCreateStatEventCmdExecuteRejectsValueOutsideStatRangeBeforeInsert(t *testing.T) {
	min, max := 0.0, 10.0
	stat, err := metric.NewStat(metric.NewStatDto{Name: "kills", MinValue: &min, MaxValue: &max})
	if err != nil {
		t.Fatal(err)
	}
	statRepo := &createStatEventStatRepoFake{stat: stat}
	eventRepo := &createStatEventRepoFake{}
	_, err = NewCreateStatEventCmd(statRepo, eventRepo).Execute(localtest.TxContext(t), CreateStatEventInput{PlayerId: uuid.New(), StatName: "kills", Value: 11})
	if err == nil {
		t.Fatalf("Execute() error = nil, want validation error")
	}
	if eventRepo.calls != 0 {
		t.Fatalf("insert calls = %d, want 0", eventRepo.calls)
	}
}
