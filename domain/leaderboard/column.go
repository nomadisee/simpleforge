package leaderboard

import (
	"simpleforge/domain/metric"
)

type ColumnDto = metric.MetricDto

type Column = metric.Metric

func NewColumn(dto ColumnDto) (Column, error) {
	return metric.NewMetric(dto)
}

func ReconstituteColumn(dto ColumnDto) Column {
	return metric.ReconstituteMetric(dto)
}
