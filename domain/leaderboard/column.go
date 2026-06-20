package leaderboard

import (
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/domain/ranking"
)

type ColumnDto struct {
	Metric metric.MetricDto

	Label      string
	Aggregator *string
}

type NewColumnDto struct {
	MetricDto metric.MetricDto
	Label     *string

	Aggregator *string
}

type Column struct {
	metric     metric.Metric
	label      string
	aggregator *ranking.Aggregator
}

func NewColumn(dto NewColumnDto) (Column, error) {
	var aggregator *ranking.Aggregator
	var err error

	if dto.MetricDto.MetricType == metric.StatMetric.String() {
		agg := ranking.SumAggregator
		aggregator = &agg

		if dto.Aggregator != nil {
			agg, err = ranking.NewAggregator(*dto.Aggregator)
			if err != nil {
				return Column{}, err
			}
		}
	}

	label := dto.MetricDto.Name
	if dto.Label != nil {
		label = *dto.Label
	}

	m, err := metric.NewMetric(dto.MetricDto)
	if err != nil {
		return Column{}, err
	}

	return Column{
		metric:     m,
		label:      label,
		aggregator: aggregator,
	}, nil
}

func (c *Column) Aggregator() *ranking.Aggregator {
	return c.aggregator
}

func (c *Column) IsStat() bool {
	return c.metric.IsStat()
}

func (c *Column) IsAttribute() bool {
	return c.metric.IsAttribute()
}

func (c *Column) Name() generic.Name {
	return c.metric.Name()
}

func (c *Column) MetricType() metric.MetricType {
	return c.metric.MetricType()
}

func (c *Column) SetName(name generic.Name) {
	c.metric.SetName(name)
}

func (c *Column) Dto() ColumnDto {
	var aggregator string

	if c.aggregator != nil {
		aggregator = (*c.aggregator).String()
	}

	return ColumnDto{
		Metric:     c.metric.Dto(),
		Label:      c.label,
		Aggregator: &aggregator,
	}
}

func ReconstituteColumn(dto ColumnDto) Column {
	m := metric.ReconstituteMetric(dto.Metric)

	var aggregator *ranking.Aggregator
	if dto.Aggregator != nil {
		agg := ranking.ReconstituteAggregator(ranking.AggregatorDto(*dto.Aggregator))
		aggregator = &agg
	}

	return Column{
		metric:     m,
		label:      dto.Label,
		aggregator: aggregator,
	}
}
