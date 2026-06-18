package metric

import (
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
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
	if !localslice.Has(metricTypes, metricType) {
		return "", localerr.Validationf("metric type %q is not supported", "use type attribute or stat", s)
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
