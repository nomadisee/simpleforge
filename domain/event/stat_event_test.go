package event

import (
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"
	"testing"

	"github.com/google/uuid"
)

func mustEventStat(t *testing.T) metric.Stat {
	t.Helper()
	min, max := 0.0, 10.0
	stat, err := metric.NewStat(metric.NewStatDto{Name: "kills", MinValue: &min, MaxValue: &max})
	if err != nil {
		t.Fatalf("NewStat() error = %v", err)
	}
	return stat
}

func TestNewStatEventRequiresValueWithinStatRange(t *testing.T) {
	stat := mustEventStat(t)
	playerID := uuid.New()

	event, err := NewStatEvent(NewStatEventDto{PlayerId: playerID, Stat: stat, Value: 10})
	if err != nil {
		t.Fatalf("NewStatEvent() error = %v", err)
	}
	if event.PlayerId().UUID() != playerID || event.Stat().Name().String() != "kills" || event.Value().Ordinal() != 10 {
		t.Fatalf("event = %#v", event.Dto())
	}

	_, err = NewStatEvent(NewStatEventDto{PlayerId: playerID, Stat: stat, Value: 11})
	if !localerr.Is(err, localerr.KindValidation) {
		t.Fatalf("NewStatEvent() error = %v, want validation", err)
	}
}

func TestStatEventDtoRoundTripPreservesPersistenceShape(t *testing.T) {
	stat := mustEventStat(t)
	dto := StatEventDto{Id: uuid.New(), PlayerId: uuid.New(), Stat: stat.Dto(), Value: 7}
	event := ReconstituteStatEvent(dto)
	got := event.Dto()
	if got.Id != dto.Id || got.PlayerId != dto.PlayerId || got.Stat.Id != dto.Stat.Id || got.Value != dto.Value {
		t.Fatalf("round trip dto = %#v, want %#v", got, dto)
	}
}
