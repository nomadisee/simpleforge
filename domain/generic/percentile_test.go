package generic

import (
	"simpleforge/locallib/localerr"
	"testing"
)

func TestNewPercentileAcceptsInclusiveRankingBounds(t *testing.T) {
	tests := []struct {
		name    string
		value   int
		wantErr bool
	}{
		{name: "accepts one", value: 1},
		{name: "accepts middle", value: 50},
		{name: "accepts hundred", value: 100},
		{name: "rejects zero", value: 0, wantErr: true},
		{name: "rejects above hundred", value: 101, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			percentile, err := NewPercentile(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewPercentile() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if !localerr.Is(err, localerr.KindValidation) {
					t.Fatalf("error kind = %v, want validation", err)
				}
				return
			}
			if percentile.Value() != tt.value {
				t.Fatalf("Value() = %d, want %d", percentile.Value(), tt.value)
			}
		})
	}
}

func TestReconstitutePercentilePreservesStoredValue(t *testing.T) {
	if got := ReconstitutePercentile(37).Value(); got != 37 {
		t.Fatalf("Value() = %d, want 37", got)
	}
}
