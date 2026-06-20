package ranking

import (
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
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
	if !localslice.Has(aggregators, operator) {
		return "", localerr.Validationf("ranking formula aggregator %q is not supported", "use one of sum, avg, min, or max", s)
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
