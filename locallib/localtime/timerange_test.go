package localtime

import (
	"testing"
	"time"

	"simpleforge/locallib/localerr"
)

func TestNewTimeRangeAllowsOpenEndedRange(t *testing.T) {
	start := time.Date(2026, 6, 19, 1, 2, 3, 0, time.UTC)

	got, err := NewTimeRange(start, nil)
	if err != nil {
		t.Fatalf("NewTimeRange() error = %v", err)
	}
	if !got.StartTime().Equal(start) {
		t.Fatalf("StartTime() = %v, want %v", got.StartTime(), start)
	}
	if got.EndTime() != nil {
		t.Fatalf("EndTime() = %v, want nil", got.EndTime())
	}
}

func TestNewTimeRangeAllowsEndEqualToStart(t *testing.T) {
	start := time.Date(2026, 6, 19, 1, 2, 3, 0, time.UTC)
	end := start

	got, err := NewTimeRange(start, &end)
	if err != nil {
		t.Fatalf("NewTimeRange() error = %v", err)
	}
	if got.EndTime() == nil || !got.EndTime().Equal(end) {
		t.Fatalf("EndTime() = %v, want %v", got.EndTime(), end)
	}
}

func TestNewTimeRangeRejectsEndBeforeStart(t *testing.T) {
	start := time.Date(2026, 6, 19, 1, 2, 3, 0, time.UTC)
	end := start.Add(-time.Second)

	_, err := NewTimeRange(start, &end)
	if err == nil {
		t.Fatalf("NewTimeRange() error = nil, want validation error")
	}
	if !localerr.Is(err, localerr.KindValidation) {
		t.Fatalf("NewTimeRange() error = %v, want validation", err)
	}
}

func TestReconstituteTimeRangeRestoresPersistedValuesWithoutValidation(t *testing.T) {
	start := time.Date(2026, 6, 19, 1, 2, 3, 0, time.UTC)
	end := start.Add(-time.Second)

	got := ReconstituteTimeRange(start, &end)
	if !got.StartTime().Equal(start) {
		t.Fatalf("StartTime() = %v, want %v", got.StartTime(), start)
	}
	if got.EndTime() == nil || !got.EndTime().Equal(end) {
		t.Fatalf("EndTime() = %v, want %v", got.EndTime(), end)
	}
}
