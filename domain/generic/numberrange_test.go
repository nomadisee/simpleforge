package generic

import (
	"simpleforge/locallib/localerr"
	"testing"
)

func TestNewNumberRange(t *testing.T) {
	tests := []struct {
		name    string
		min     float64
		max     float64
		wantErr bool
	}{
		{name: "allows min less than max", min: 1, max: 10},
		{name: "allows min equal max", min: 5, max: 5},
		{name: "rejects min greater than max", min: 10, max: 1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rangeValue, err := NewNumberRange(tt.min, tt.max)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewNumberRange() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewNumberRange() error kind = %v, want validation", err)
			}

			if tt.wantErr {
				return
			}

			if rangeValue.Min() != tt.min || rangeValue.Max() != tt.max {
				t.Fatalf("range = [%v, %v], want [%v, %v]", rangeValue.Min(), rangeValue.Max(), tt.min, tt.max)
			}
		})
	}
}

func TestNumberRangeContains(t *testing.T) {
	rangeValue, err := NewNumberRange(1, 10)
	if err != nil {
		t.Fatalf("NewNumberRange() error = %v", err)
	}

	tests := []struct {
		name  string
		value Number
		want  bool
	}{
		{name: "contains min", value: 1, want: true},
		{name: "contains middle", value: 5, want: true},
		{name: "contains max", value: 10, want: true},
		{name: "does not contain below min", value: 0, want: false},
		{name: "does not contain above max", value: 11, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rangeValue.Contains(tt.value); got != tt.want {
				t.Fatalf("Contains(%v) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func TestReconstituteNumberRangePreservesStoredBounds(t *testing.T) {
	rangeValue := ReconstituteNumberRange(-10, 25)
	if rangeValue.Min() != -10 || rangeValue.Max() != 25 {
		t.Fatalf("range = [%v, %v], want [-10, 25]", rangeValue.Min(), rangeValue.Max())
	}
}
