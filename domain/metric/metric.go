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

func (m *Metric) SetName(name generic.Name) {
	m.name = name
}

func (m *Metric) MetricType() MetricType {
	return m.metricType
}

func (m *Metric) Name() generic.Name {
	return m.name
}

func (m *Metric) IsAttribute() bool {
	return m.metricType.IsAttribute()
}

func (m *Metric) IsStat() bool {
	return m.metricType.IsStat()
}

func (m *Metric) Dto() MetricDto {
	return MetricDto{
		MetricType: m.metricType.String(),
		Name:       m.name.String(),
	}
}

func ReconstituteMetric(dto MetricDto) Metric {
	return Metric{
		metricType: MetricType(dto.MetricType),
		name:       generic.Name(dto.Name),
	}
}
