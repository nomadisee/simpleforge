package metric

import (
	"math"
	"simpleforge/domain/generic"
	"simpleforge/locallib/localerr"
	"testing"

	"github.com/google/uuid"
)

func ptrFloat64(value float64) *float64 { return &value }

func TestNewStatEnforcesNameAndRange(t *testing.T) {
	tests := []struct {
		name    string
		dto     NewStatDto
		wantErr bool
	}{
		{name: "accepts bounded stat", dto: NewStatDto{Name: "kills", MinValue: ptrFloat64(0), MaxValue: ptrFloat64(100)}},
		{name: "accepts equal min and max", dto: NewStatDto{Name: "flag", MinValue: ptrFloat64(1), MaxValue: ptrFloat64(1)}},
		{name: "defaults omitted bounds to full float range", dto: NewStatDto{Name: "score"}},
		{name: "rejects blank name", dto: NewStatDto{Name: "  ", MinValue: ptrFloat64(0), MaxValue: ptrFloat64(1)}, wantErr: true},
		{name: "rejects inverted range", dto: NewStatDto{Name: "score", MinValue: ptrFloat64(10), MaxValue: ptrFloat64(1)}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stat, err := NewStat(tt.dto)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewStat() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if !localerr.Is(err, localerr.KindValidation) {
					t.Fatalf("NewStat() error kind = %v, want validation", err)
				}
				return
			}
			if stat.Name().String() != tt.dto.Name {
				t.Fatalf("Name() = %q, want %q", stat.Name().String(), tt.dto.Name)
			}
			if tt.dto.MinValue == nil && stat.ValueRange().Min() != -math.MaxFloat64 {
				t.Fatalf("default min = %v, want %v", stat.ValueRange().Min(), -math.MaxFloat64)
			}
			if tt.dto.MaxValue == nil && stat.ValueRange().Max() != math.MaxFloat64 {
				t.Fatalf("default max = %v, want %v", stat.ValueRange().Max(), math.MaxFloat64)
			}
		})
	}
}

func TestStatValidatesValuesInclusively(t *testing.T) {
	stat, err := NewStat(NewStatDto{Name: "kills", MinValue: ptrFloat64(0), MaxValue: ptrFloat64(10)})
	if err != nil {
		t.Fatalf("NewStat() error = %v", err)
	}

	for _, value := range []generic.Number{0, 5, 10} {
		if !stat.IsValidValue(value) {
			t.Fatalf("IsValidValue(%v) = false, want true", value)
		}
	}
	for _, value := range []generic.Number{-1, 11} {
		if stat.IsValidValue(value) {
			t.Fatalf("IsValidValue(%v) = true, want false", value)
		}
	}
}

func TestStatDtoRoundTripPreservesPersistenceShape(t *testing.T) {
	id := uuid.New()
	dto := StatDto{Id: id, Name: "kills", MinValue: -5, MaxValue: 50}
	stat := ReconstituteStat(dto)
	got := stat.Dto()
	if got != dto {
		t.Fatalf("round trip dto = %#v, want %#v", got, dto)
	}
}
