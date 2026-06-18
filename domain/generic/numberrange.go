package generic

import "simpleforge/locallib/localerr"

type NumberRange struct {
	min float64
	max float64
}

func NewNumberRange(min, max float64) (NumberRange, error) {
	if min > max {
		return NumberRange{}, localerr.Validation(
			"min must be less than or equal to max",
			"verify your min is less than or equal to your max",
		)
	}

	return NumberRange{
		min: min,
		max: max,
	}, nil
}

func (nr NumberRange) Contains(n Number) bool {
	return float64(n) >= nr.min && float64(n) <= nr.max
}

func (nr NumberRange) Min() float64 {
	return nr.min
}

func (nr NumberRange) Max() float64 {
	return nr.max
}

func ReconstituteNumberRange(min, max float64) NumberRange {
	return NumberRange{
		min: min,
		max: max,
	}
}
