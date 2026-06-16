package metric

import "simpleforge/domain/generic"

type MetricDto struct {
	MetricType string
	Name       string
}

type Metric struct {
	metricType MetricType
	name       generic.Name
}

func NewMetric(dto MetricDto) (Metric, error) {
	metricType, err := NewMetricType(dto.MetricType)
	if err != nil {
		return Metric{}, err
	}

	return Metric{
		metricType: metricType,
		name:       generic.Name(dto.Name),
	}, nil
}

func (c Metric) SetName(name generic.Name) {
	c.name = name
}

func (c Metric) MetricType() MetricType {
	return c.metricType
}

func (c Metric) Name() generic.Name {
	return c.name
}

func (c Metric) IsAttribute() bool {
	return c.metricType.IsAttribute()
}

func (c Metric) IsStat() bool {
	return c.metricType.IsStat()
}

func (c Metric) Dto() MetricDto {
	return MetricDto{
		MetricType: c.metricType.String(),
		Name:       c.name.String(),
	}
}

func ReconstituteMetric(dto MetricDto) Metric {
	return Metric{
		metricType: MetricType(dto.MetricType),
		name:       generic.Name(dto.Name),
	}
}
