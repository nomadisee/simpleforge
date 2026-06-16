package metric

import "simpleforge/domain/leaderboard"

type MetricChangedEvent struct {
	metric leaderboard.Column
}

func (e MetricChangedEvent) EventName() string {
	return "metric.metric_changed"
}
