package metric

import (
	"math"
	"simpleforge/domain/generic"
	"simpleforge/locallib/localerr"
	"testing"

	"github.com/google/uuid"
)

func floatPtr(f float64) *float64 {
	return &f
}

func TestNewStat(t *testing.T) {
	tests := []struct {
		name    string
		dto     NewStatDto
		wantMin float64
		wantMax float64
		wantErr bool
	}{
		{
			name: "valid stat with explicit range",
			dto: NewStatDto{
				Name:     "damage",
				MinValue: floatPtr(0),
				MaxValue: floatPtr(100),
			},
			wantMin: 0,
			wantMax: 100,
		},
		{
			name: "valid stat defaults missing range",
			dto: NewStatDto{
				Name: "damage",
			},
			wantMin: math.SmallestNonzeroFloat64,
			wantMax: math.MaxFloat64,
		},
		{
			name: "rejects empty name",
			dto: NewStatDto{
				Name:     "",
				MinValue: floatPtr(0),
				MaxValue: floatPtr(100),
			},
			wantErr: true,
		},
		{
			name: "rejects whitespace name",
			dto: NewStatDto{
				Name:     "   ",
				MinValue: floatPtr(0),
				MaxValue: floatPtr(100),
			},
			wantErr: true,
		},
		{
			name: "rejects min greater than max",
			dto: NewStatDto{
				Name:     "damage",
				MinValue: floatPtr(10),
				MaxValue: floatPtr(1),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stat, err := NewStat(tt.dto)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewStat() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewStat() error kind = %v, want validation", err)
			}

			if tt.wantErr {
				return
			}

			if stat.Id().UUID() == uuid.Nil {
				t.Fatal("NewStat() generated nil id")
			}

			if stat.Name().String() != tt.dto.Name {
				t.Fatalf("stat.Name() = %q, want %q", stat.Name().String(), tt.dto.Name)
			}

			if stat.ValueRange().Min() != tt.wantMin || stat.ValueRange().Max() != tt.wantMax {
				t.Fatalf("stat.ValueRange() = [%v, %v], want [%v, %v]", stat.ValueRange().Min(), stat.ValueRange().Max(), tt.wantMin, tt.wantMax)
			}
		})
	}
}

func TestStatIsValidValue(t *testing.T) {
	stat, err := NewStat(NewStatDto{Name: "damage", MinValue: floatPtr(0), MaxValue: floatPtr(10)})
	if err != nil {
		t.Fatalf("NewStat() error = %v", err)
	}

	tests := []struct {
		name  string
		value generic.Number
		want  bool
	}{
		{name: "min is valid", value: 0, want: true},
		{name: "middle is valid", value: 5, want: true},
		{name: "max is valid", value: 10, want: true},
		{name: "below min is invalid", value: -1, want: false},
		{name: "above max is invalid", value: 11, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stat.IsValidValue(tt.value); got != tt.want {
				t.Fatalf("IsValidValue(%v) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func TestReconstituteStat(t *testing.T) {
	id := uuid.New()

	stat := ReconstituteStat(StatDto{Id: id, Name: "damage", MinValue: 1, MaxValue: 99})

	if stat.Id().UUID() != id {
		t.Fatalf("stat.Id() = %v, want %v", stat.Id().UUID(), id)
	}

	if stat.Name().String() != "damage" {
		t.Fatalf("stat.Name() = %q, want damage", stat.Name().String())
	}

	if stat.ValueRange().Min() != 1 || stat.ValueRange().Max() != 99 {
		t.Fatalf("stat.ValueRange() = [%v, %v], want [1, 99]", stat.ValueRange().Min(), stat.ValueRange().Max())
	}
}
