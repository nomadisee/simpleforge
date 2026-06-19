package repo

import (
	"context"
	"errors"
	"simpleforge/domain/event"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localtest"
	"testing"

	"github.com/google/uuid"
)

type statDbFake struct {
	stats        []metric.StatDto
	byName       metric.StatDto
	existing     metric.StatDto
	found        bool
	inserted     metric.StatDto
	updated      metric.StatDto
	invalidCount int64
	deleted      uuid.UUID
	err          error
	calls        []string
	gotName      string
}

func (f *statDbFake) call(name string) { f.calls = append(f.calls, name) }
func (f *statDbFake) GetStats(ctx context.Context) ([]metric.StatDto, error) {
	f.call("GetStats")
	return f.stats, f.err
}
func (f *statDbFake) GetStatByName(ctx context.Context, name string) (metric.StatDto, error) {
	f.call("GetStatByName")
	f.gotName = name
	return f.byName, f.err
}
func (f *statDbFake) GetActiveStatByNameForUpdate(ctx context.Context, name string) (metric.StatDto, bool, error) {
	f.call("GetActiveStatByNameForUpdate")
	f.gotName = name
	return f.existing, f.found, f.err
}
func (f *statDbFake) InsertStat(ctx context.Context, dto metric.StatDto) (metric.StatDto, error) {
	f.call("InsertStat")
	if f.inserted.Name != "" {
		return f.inserted, f.err
	}
	return dto, f.err
}
func (f *statDbFake) CountInvalidStatEvents(ctx context.Context, statId uuid.UUID, min, max float64) (int64, error) {
	f.call("CountInvalidStatEvents")
	return f.invalidCount, f.err
}
func (f *statDbFake) UpdateStatRange(ctx context.Context, id uuid.UUID, min, max float64) (metric.StatDto, error) {
	f.call("UpdateStatRange")
	if f.updated.Name != "" {
		return f.updated, f.err
	}
	return metric.StatDto{Id: id, Name: f.existing.Name, MinValue: min, MaxValue: max}, f.err
}
func (f *statDbFake) ClampInvalidStatEvents(ctx context.Context, statId uuid.UUID, min, max float64) error {
	f.call("ClampInvalidStatEvents")
	return f.err
}
func (f *statDbFake) RetireInvalidStatEvents(ctx context.Context, statId uuid.UUID, min, max float64) error {
	f.call("RetireInvalidStatEvents")
	return f.err
}
func (f *statDbFake) DeleteStat(ctx context.Context, name string) (uuid.UUID, error) {
	f.call("DeleteStat")
	f.gotName = name
	return f.deleted, f.err
}
func callSeq(got []string, want ...string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
func newTestStat(t *testing.T, name string, min, max float64) metric.Stat {
	t.Helper()
	s, err := metric.NewStat(metric.NewStatDto{Name: name, MinValue: &min, MaxValue: &max})
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func TestStatRepoUpsertStatInsertsWhenStatDoesNotExist(t *testing.T) {
	stat := newTestStat(t, "kills", 0, 100)
	db := &statDbFake{found: false, inserted: stat.Dto()}
	got, err := NewStatRepo(db).UpsertStat(localtest.TxContext(t), stat, event.InvalidEventBehaviorReject)
	if err != nil {
		t.Fatal(err)
	}
	if !callSeq(db.calls, "GetActiveStatByNameForUpdate", "InsertStat") {
		t.Fatalf("calls=%v", db.calls)
	}
	if got.Name().String() != "kills" {
		t.Fatalf("got=%+v", got.Dto())
	}
}
func TestStatRepoUpsertStatRejectsRangeChangeWhenExistingEventsWouldBecomeInvalid(t *testing.T) {
	stat := newTestStat(t, "kills", 0, 10)
	existing := metric.StatDto{Id: uuid.New(), Name: "kills", MinValue: 0, MaxValue: 100}
	db := &statDbFake{found: true, existing: existing, invalidCount: 2}
	_, err := NewStatRepo(db).UpsertStat(localtest.TxContext(t), stat, event.InvalidEventBehaviorReject)
	if err == nil {
		t.Fatal("want conflict")
	}
	if !callSeq(db.calls, "GetActiveStatByNameForUpdate", "CountInvalidStatEvents") {
		t.Fatalf("calls=%v", db.calls)
	}
}
func TestStatRepoUpsertStatClampUpdatesRangeBeforeClampingEvents(t *testing.T) {
	stat := newTestStat(t, "kills", 100, 200)
	existing := metric.StatDto{Id: uuid.New(), Name: "kills", MinValue: 0, MaxValue: 100}
	db := &statDbFake{found: true, existing: existing}
	_, err := NewStatRepo(db).UpsertStat(localtest.TxContext(t), stat, event.InvalidEventBehaviorClamp)
	if err != nil {
		t.Fatal(err)
	}
	if !callSeq(db.calls, "GetActiveStatByNameForUpdate", "UpdateStatRange", "ClampInvalidStatEvents") {
		t.Fatalf("calls=%v", db.calls)
	}
}
func TestStatRepoUpsertStatRetireRetiresEventsBeforeUpdatingRange(t *testing.T) {
	stat := newTestStat(t, "kills", 100, 200)
	existing := metric.StatDto{Id: uuid.New(), Name: "kills", MinValue: 0, MaxValue: 100}
	db := &statDbFake{found: true, existing: existing}
	_, err := NewStatRepo(db).UpsertStat(localtest.TxContext(t), stat, event.InvalidEventBehaviorRetire)
	if err != nil {
		t.Fatal(err)
	}
	if !callSeq(db.calls, "GetActiveStatByNameForUpdate", "RetireInvalidStatEvents", "UpdateStatRange") {
		t.Fatalf("calls=%v", db.calls)
	}
}
func TestStatRepoUpsertStatRejectsUnsupportedInvalidEventBehavior(t *testing.T) {
	stat := newTestStat(t, "kills", 0, 10)
	db := &statDbFake{found: true, existing: metric.StatDto{Id: uuid.New(), Name: "kills", MinValue: 0, MaxValue: 100}}
	_, err := NewStatRepo(db).UpsertStat(localtest.TxContext(t), stat, event.InvalidEventBehavior("explode"))
	if err == nil {
		t.Fatal("want validation")
	}
	if !callSeq(db.calls, "GetActiveStatByNameForUpdate") {
		t.Fatalf("calls=%v", db.calls)
	}
}
func TestStatRepoGetStatsMapsDtos(t *testing.T) {
	id := uuid.New()
	db := &statDbFake{stats: []metric.StatDto{{Id: id, Name: "kills", MinValue: 0, MaxValue: 10}}}
	got, err := NewStatRepo(db).GetStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Id().UUID() != id || got[0].Name().String() != "kills" {
		t.Fatalf("got=%+v", got)
	}
}
func TestStatRepoDeleteStatReturnsDeletedId(t *testing.T) {
	id := uuid.New()
	db := &statDbFake{deleted: id}
	got, err := NewStatRepo(db).DeleteStat(context.Background(), generic.Name("kills"))
	if err != nil {
		t.Fatal(err)
	}
	if db.gotName != "kills" || got.UUID() != id {
		t.Fatalf("got=%s", got.UUID())
	}
}
func TestStatRepoPropagatesDbError(t *testing.T) {
	want := errors.New("db failed")
	db := &statDbFake{err: want}
	_, err := NewStatRepo(db).GetStats(context.Background())
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
