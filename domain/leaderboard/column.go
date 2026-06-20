package leaderboard

import (
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/domain/ranking"
	"simpleforge/locallib/localerr"
	"strings"
)

type ColumnDto struct {
	Metric metric.MetricDto

	Label      string
	Aggregator *string
}

type NewColumnDto struct {
	Metric     metric.MetricDto
	Label      *string
	Aggregator *string
}

type Column struct {
	metric     metric.Metric
	label      generic.Name
	aggregator *ranking.Aggregator
}

func NewColumn(dto NewColumnDto) (Column, error) {
	var aggregator *ranking.Aggregator
	var err error

	if dto.Metric.MetricType == metric.StatMetric.String() {
		agg := ranking.SumAggregator
		aggregator = &agg

		if dto.Aggregator != nil {
			agg, err = ranking.NewAggregator(*dto.Aggregator)
			if err != nil {
				return Column{}, err
			}
		}
	}

	label := dto.Metric.Name
	if dto.Label != nil {
		if strings.TrimSpace(*dto.Label) == "" {
			return Column{}, localerr.Validation("leaderboard column label cannot be empty", "use a label that is neither spaces nor \"\"")
		}

		label = *dto.Label
	}

	m, err := metric.NewMetric(dto.Metric)
	if err != nil {
		return Column{}, err
	}

	return Column{
		metric:     m,
		label:      generic.Name(label),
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

func (c *Column) Label() generic.Name {
	return c.label
}

func (c *Column) MetricType() metric.MetricType {
	return c.metric.MetricType()
}

func (c *Column) SetName(name generic.Name) {
	c.metric.SetName(name)
}

func (c *Column) Dto() ColumnDto {
	var aggregator *string
	if c.aggregator != nil {
		value := c.aggregator.String()
		aggregator = &value
	}

	return ColumnDto{
		Metric:     c.metric.Dto(),
		Label:      c.label.String(),
		Aggregator: aggregator,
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
		label:      generic.Name(dto.Label),
		aggregator: aggregator,
	}
}
