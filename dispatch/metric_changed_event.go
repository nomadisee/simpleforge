package dispatch

import (
	"simpleforge/domain/metric"
)

type MetricChangedEvent struct {
	OldMetric metric.Metric
	Stat      *metric.Stat
	Attribute *metric.Attribute
}

func (e MetricChangedEvent) EventName() string {
	return "metric.metric_changed"
}
