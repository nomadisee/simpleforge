package metric

import (
	"simpleforge/locallib/localerr"
	"testing"
)

func TestNewMetricTypeSupportsOnlyDomainMetricTypes(t *testing.T) {
	tests := []struct {
		name, value string
		want        MetricType
		wantErr     bool
	}{
		{name: "attribute", value: "attribute", want: AttributeMetric},
		{name: "stat", value: "stat", want: StatMetric},
		{name: "rejects unknown", value: "player", wantErr: true},
		{name: "rejects uppercase", value: "STAT", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewMetricType(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewMetricType() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if !localerr.Is(err, localerr.KindValidation) {
					t.Fatalf("error kind = %v, want validation", err)
				}
				return
			}
			if got != tt.want || got.String() != tt.value {
				t.Fatalf("NewMetricType() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMetricTypePredicatesAreMutuallyExclusive(t *testing.T) {
	if !AttributeMetric.IsAttribute() || AttributeMetric.IsStat() {
		t.Fatalf("attribute metric predicates are wrong")
	}
	if !StatMetric.IsStat() || StatMetric.IsAttribute() {
		t.Fatalf("stat metric predicates are wrong")
	}
}
