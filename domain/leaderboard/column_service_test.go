package leaderboard

import (
	"simpleforge/locallib/localerr"
	"testing"
)

func TestNewColumnsPreservesDisplayOrderAndSeparatesUniquenessByMetricType(t *testing.T) {
	columns, err := NewColumns([]ColumnDto{
		{MetricType: "attribute", Name: "class"},
		{MetricType: "stat", Name: "kills"},
		{MetricType: "attribute", Name: "region"},
	})
	if err != nil {
		t.Fatalf("NewColumns() error = %v", err)
	}
	if got := columns[0].Name().String(); got != "class" {
		t.Fatalf("columns[0] = %q, want class", got)
	}
	if got := columns[1].Name().String(); got != "kills" {
		t.Fatalf("columns[1] = %q, want kills", got)
	}

	_, err = NewColumns([]ColumnDto{{MetricType: "attribute", Name: "score"}, {MetricType: "stat", Name: "score"}})
	if err != nil {
		t.Fatalf("NewColumns() should allow same display name across different metric types: %v", err)
	}
}

func TestNewColumnsRejectsDuplicateColumnsWithinSameMetricType(t *testing.T) {
	tests := []struct {
		name    string
		columns []ColumnDto
	}{
		{name: "duplicate attributes", columns: []ColumnDto{{MetricType: "attribute", Name: "class"}, {MetricType: "attribute", Name: "class"}}},
		{name: "duplicate stats", columns: []ColumnDto{{MetricType: "stat", Name: "kills"}, {MetricType: "stat", Name: "kills"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewColumns(tt.columns)
			if !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewColumns() error = %v, want validation", err)
			}
		})
	}
}
