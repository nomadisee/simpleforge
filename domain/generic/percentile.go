package generic

import "simpleforge/locallib/localerr"

type percentile int

type Percentile struct {
	percentile percentile
}

func NewPercentile(perc int) (Percentile, error) {
	if perc < 1 || perc > 100 {
		return Percentile{}, localerr.Validation("percentile must be between 1 and 100 inclusive", "use an integer between 1 and 100, inclusive")
	}

	return Percentile{
		percentile: percentile(perc),
	}, nil
}

func (p Percentile) Value() int {
	return int(p.percentile)
}

func ReconstitutePercentile(perc int) Percentile {
	p := percentile(perc)

	return Percentile{percentile: p}
}
