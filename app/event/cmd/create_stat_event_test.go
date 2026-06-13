package cmd

import (
	"context"
	"errors"
	"simpleforge/app/player/cmd"
	"simpleforge/domain/event"
	"testing"

	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"

	"github.com/google/uuid"
)

type fakeCmdStatByNameRepo struct {
	gotName generic.Name
	stat    metric.Stat
	err     error
}

func (r *fakeCmdStatByNameRepo) GetStatByName(_ context.Context, name generic.Name) (metric.Stat, error) {
	r.gotName = name
	if r.err != nil {
		return metric.Stat{}, r.err
	}
	return r.stat, nil
}

type fakeStatEventInsertRepo struct {
	inserted []event.StatEvent
	err      error
}

func (r *fakeStatEventInsertRepo) InsertStatEvent(_ context.Context, statEvent event.StatEvent) (event.StatEvent, error) {
	r.inserted = append(r.inserted, statEvent)
	if r.err != nil {
		return event.StatEvent{}, r.err
	}
	return statEvent, nil
}

func mustCmdStat(t *testing.T) metric.Stat {
	t.Helper()

	min := 0.0
	max := 100.0
	stat, err := metric.NewStat(metric.NewStatDto{Name: "damage", MinValue: &min, MaxValue: &max})
	if err != nil {
		t.Fatalf("metric.NewStat() error = %v", err)
	}

	return stat
}

func TestCreateStatEventCmdExecute(t *testing.T) {
	playerId := uuid.New()

	tests := []struct {
		name        string
		input       CreateStatEventInput
		statRepoErr error
		eventErr    error
		wantErr     bool
	}{
		{name: "valid input inserts stat event", input: CreateStatEventInput{PlayerId: playerId, StatName: "damage", Value: 42}},
		{name: "stat repo error propagates", input: CreateStatEventInput{PlayerId: playerId, StatName: "damage", Value: 42}, statRepoErr: errors.New("lookup failed"), wantErr: true},
		{name: "invalid stat value does not insert", input: CreateStatEventInput{PlayerId: playerId, StatName: "damage", Value: 101}, wantErr: true},
		{name: "event repo error propagates", input: CreateStatEventInput{PlayerId: playerId, StatName: "damage", Value: 42}, eventErr: errors.New("insert failed"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			statRepo := &fakeCmdStatByNameRepo{stat: mustCmdStat(t), err: tt.statRepoErr}
			eventRepo := &fakeStatEventInsertRepo{err: tt.eventErr}
			command := NewCreateStatEventCmd(statRepo, eventRepo)

			output, err := command.Execute(cmd.txContext(), tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.statRepoErr != nil && !errors.Is(err, tt.statRepoErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tt.statRepoErr)
			}

			if tt.eventErr != nil && !errors.Is(err, tt.eventErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tt.eventErr)
			}

			if statRepo.gotName != generic.Name(tt.input.StatName) {
				t.Fatalf("stat repo name = %q, want %q", statRepo.gotName, tt.input.StatName)
			}

			if tt.wantErr {
				return
			}

			if len(eventRepo.inserted) != 1 {
				t.Fatalf("event repo insert count = %d, want 1", len(eventRepo.inserted))
			}

			if output.PlayerId != playerId || output.StatName != "damage" || output.Value != 42 {
				t.Fatalf("output = %+v, want damage stat event", output)
			}
		})
	}
}

func TestCreateStatEventCmdExecuteMissingTxRunner(t *testing.T) {
	statRepo := &fakeCmdStatByNameRepo{stat: mustCmdStat(t)}
	eventRepo := &fakeStatEventInsertRepo{}
	command := NewCreateStatEventCmd(statRepo, eventRepo)

	_, err := command.Execute(context.Background(), CreateStatEventInput{PlayerId: uuid.New(), StatName: "damage", Value: 42})
	if !errors.Is(err, localctx.ErrMissingTxRunner) {
		t.Fatalf("Execute() error = %v, want missing tx runner", err)
	}
}
