package metric

import (
	"simpleforge/locallib/lerr"
	"simpleforge/locallib/lslice"
)

type MetricType string

const (
	AttributeMetric MetricType = "attribute"
	StatMetric      MetricType = "stat"
)

var (
	metricTypes = []MetricType{AttributeMetric, StatMetric}
)

func NewMetricType(s string) (MetricType, error) {
	metricType := MetricType(s)
	if !lslice.Has(metricTypes, metricType) {
		return "", lerr.Validationf("metric type %q is not supported", "use type attribute or stat", s)
	}

	return metricType, nil
}

func (c MetricType) IsAttribute() bool {
	return c == AttributeMetric
}

func (c MetricType) IsStat() bool {
	return c == StatMetric
}

func (c MetricType) String() string {
	return string(c)
}
