package metric

import "testing"

func TestNewMetricCreatesTypedDisplayColumn(t *testing.T) {
	metric, err := NewMetric(MetricDto{MetricType: "stat", Name: "kills"})
	if err != nil {
		t.Fatalf("NewMetric() error = %v", err)
	}
	if !metric.IsStat() || metric.IsAttribute() {
		t.Fatalf("metric predicates = stat:%v attribute:%v, want stat only", metric.IsStat(), metric.IsAttribute())
	}
	if metric.Name().String() != "kills" {
		t.Fatalf("Name() = %q", metric.Name().String())
	}
}

func TestMetricDtoRoundTripPreservesTypeAndName(t *testing.T) {
	dto := MetricDto{MetricType: "attribute", Name: "class"}
	metric := ReconstituteMetric(dto)
	if got := metric.Dto(); got != dto {
		t.Fatalf("round trip dto = %#v, want %#v", got, dto)
	}
}
