package repo

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"simpleforge/domain/event"
	"simpleforge/domain/metric"
	"testing"
	"time"
)

type statDbFake struct{}

func (statDbFake) GetStats(ctx context.Context) ([]metric.StatDto, error) { return nil, nil }
func (statDbFake) GetStatByName(ctx context.Context, name string) (metric.StatDto, error) {
	return metric.StatDto{}, nil
}

type statEventDbFake struct {
	got   event.StatEventDto
	gotId uuid.UUID
	rows  []event.StatEventSearchDto
	err   error
	calls map[string]int
}

func (f *statEventDbFake) inc(k string) {
	if f.calls == nil {
		f.calls = map[string]int{}
	}
	f.calls[k]++
}
func (f *statEventDbFake) InsertStatEvent(ctx context.Context, e event.StatEventDto) error {
	f.inc("InsertStatEvent")
	f.got = e
	return f.err
}
func (f *statEventDbFake) DeleteStatEvent(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	f.inc("DeleteStatEvent")
	f.gotId = id
	return id, f.err
}
func (f *statEventDbFake) GetStatEventsByPlayer(ctx context.Context, p uuid.UUID, s *string, l, o int) ([]event.StatEventSearchDto, error) {
	f.inc("GetStatEventsByPlayer")
	return f.rows, f.err
}
func newRepoStatEvent(t *testing.T) event.StatEvent {
	t.Helper()
	stat, err := metric.NewStat(metric.NewStatDto{Name: "kills"})
	if err != nil {
		t.Fatal(err)
	}
	e, err := event.NewStatEvent(event.NewStatEventDto{PlayerId: uuid.New(), Stat: stat, Value: 5})
	if err != nil {
		t.Fatal(err)
	}
	return e
}
func TestStatEventRepoInsertStatEventPersistsDtoAndReturnsDomainEvent(t *testing.T) {
	e := newRepoStatEvent(t)
	db := &statEventDbFake{}
	got, err := NewStatEventRepo(statDbFake{}, db).InsertStatEvent(context.Background(), e)
	if err != nil {
		t.Fatal(err)
	}
	if db.calls["InsertStatEvent"] != 1 || db.got.Id != e.Id().UUID() || db.got.Value != 5 {
		t.Fatalf("db got=%+v calls=%v", db.got, db.calls)
	}
	if got.Id() != e.Id() {
		t.Fatalf("got different event")
	}
}
func TestStatEventRepoDeleteStatEventReturnsDeletedId(t *testing.T) {
	id := uuid.New()
	db := &statEventDbFake{}
	got, err := NewStatEventRepo(statDbFake{}, db).DeleteStatEvent(context.Background(), event.StatEventId(id))
	if err != nil {
		t.Fatal(err)
	}
	if db.gotId != id || got.UUID() != id {
		t.Fatalf("got=%s", got.UUID())
	}
}
func TestStatEventRepoGetStatEventsByPlayerDelegatesSearch(t *testing.T) {
	id := uuid.New()
	created := time.Now()
	db := &statEventDbFake{rows: []event.StatEventSearchDto{{Id: uuid.New(), StatName: "kills", Value: 1, CreatedAt: created}}}
	got, err := NewStatEventRepo(statDbFake{}, db).GetStatEventsByPlayer(context.Background(), id, nil, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].StatName != "kills" {
		t.Fatalf("got=%+v", got)
	}
}
func TestStatEventRepoPropagatesDbError(t *testing.T) {
	want := errors.New("db failed")
	db := &statEventDbFake{err: want}
	_, err := NewStatEventRepo(statDbFake{}, db).InsertStatEvent(context.Background(), newRepoStatEvent(t))
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
