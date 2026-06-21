package ranking

import (
	"simpleforge/locallib/lerr"
	"simpleforge/locallib/lslice"
)

type Aggregator string

type AggregatorDto string

const (
	SumAggregator Aggregator = "sum"
	AvgAggregator Aggregator = "avg"
	MinAggregator Aggregator = "min"
	MaxAggregator Aggregator = "max"
)

var aggregators = []Aggregator{
	SumAggregator,
	AvgAggregator,
	MinAggregator,
	MaxAggregator,
}

func NewAggregator(s string) (Aggregator, error) {
	operator := Aggregator(s)
	if !lslice.Has(aggregators, operator) {
		return "", lerr.Validationf("ranking formula aggregator %q is not supported", "use one of sum, avg, min, or max", s)
	}

	return operator, nil
}

func ReconstituteAggregator(dto AggregatorDto) Aggregator {
	return Aggregator(dto)
}

func (o Aggregator) String() string {
	return string(o)
}

func (o Aggregator) Dto() AggregatorDto {
	return AggregatorDto(o)
}
