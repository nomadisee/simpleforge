package ranking

import (
	"math"
	"simpleforge/domain/metric"
)

type expressionRange struct {
	min *float64
	max *float64
}

func newKnownRange(min float64, max float64) expressionRange {
	return expressionRange{min: &min, max: &max}
}

func unknownRange() expressionRange {
	return expressionRange{}
}

func inferExpressionRange(e Expression, statsByName map[string]metric.Stat) expressionRange {
	if e.IsConstant() {
		return newKnownRange(e.Constant(), e.Constant())
	}

	if e.IsStat() {
		stat, ok := statsByName[e.Stat().String()]
		if !ok {
			return unknownRange()
		}

		return newKnownRange(stat.ValueRange().Min(), stat.ValueRange().Max())
	}

	if !e.IsOperator() {
		return unknownRange()
	}

	switch e.Operator() {
	case AddOperator:
		return inferAddRange(e.args, statsByName)
	case SubtractOperator:
		return inferSubtractRange(e.args[0], e.args[1], statsByName)
	case MultiplyOperator:
		return inferMultiplyRange(e.args, statsByName)
	case DivideOperator:
		return inferDivideRange(e.args[0], e.args[1], statsByName)
	case MinOperator:
		return inferMinRange(e.args, statsByName)
	case MaxOperator:
		return inferMaxRange(e.args, statsByName)
	case PowerOperator:
		return inferPowerRange(e.args[0], e.args[1], statsByName)
	default:
		return unknownRange()
	}
}

func inferAddRange(args []Expression, statsByName map[string]metric.Stat) expressionRange {
	min := 0.0
	max := 0.0

	for _, arg := range args {
		rangeValue := inferExpressionRange(arg, statsByName)
		if rangeValue.min == nil || rangeValue.max == nil {
			return unknownRange()
		}

		min += *rangeValue.min
		max += *rangeValue.max
	}

	return newKnownRange(min, max)
}

func inferSubtractRange(left Expression, right Expression, statsByName map[string]metric.Stat) expressionRange {
	leftRange := inferExpressionRange(left, statsByName)
	rightRange := inferExpressionRange(right, statsByName)
	if leftRange.min == nil || leftRange.max == nil || rightRange.min == nil || rightRange.max == nil {
		return unknownRange()
	}

	return newKnownRange(*leftRange.min-*rightRange.max, *leftRange.max-*rightRange.min)
}

func inferMultiplyRange(args []Expression, statsByName map[string]metric.Stat) expressionRange {
	if len(args) == 0 {
		return unknownRange()
	}

	rangeValue := inferExpressionRange(args[0], statsByName)
	if rangeValue.min == nil || rangeValue.max == nil {
		return unknownRange()
	}

	min := *rangeValue.min
	max := *rangeValue.max

	for _, arg := range args[1:] {
		nextRange := inferExpressionRange(arg, statsByName)
		if nextRange.min == nil || nextRange.max == nil {
			return unknownRange()
		}

		min, max = multiplyBounds(min, max, *nextRange.min, *nextRange.max)
	}

	return newKnownRange(min, max)
}

func inferDivideRange(left Expression, right Expression, statsByName map[string]metric.Stat) expressionRange {
	leftRange := inferExpressionRange(left, statsByName)
	rightRange := inferExpressionRange(right, statsByName)
	if leftRange.min == nil || leftRange.max == nil || rightRange.min == nil || rightRange.max == nil {
		return unknownRange()
	}

	if rightRange.mayContainZero() {
		return unknownRange()
	}

	return multiplyBoundsRange(*leftRange.min, *leftRange.max, 1 / *rightRange.max, 1 / *rightRange.min)
}

func inferMinRange(args []Expression, statsByName map[string]metric.Stat) expressionRange {
	min := math.Inf(1)
	max := math.Inf(1)

	for _, arg := range args {
		rangeValue := inferExpressionRange(arg, statsByName)
		if rangeValue.min == nil || rangeValue.max == nil {
			return unknownRange()
		}

		min = math.Min(min, *rangeValue.min)
		max = math.Min(max, *rangeValue.max)
	}

	return newKnownRange(min, max)
}

func inferMaxRange(args []Expression, statsByName map[string]metric.Stat) expressionRange {
	min := math.Inf(-1)
	max := math.Inf(-1)

	for _, arg := range args {
		rangeValue := inferExpressionRange(arg, statsByName)
		if rangeValue.min == nil || rangeValue.max == nil {
			return unknownRange()
		}

		min = math.Max(min, *rangeValue.min)
		max = math.Max(max, *rangeValue.max)
	}

	return newKnownRange(min, max)
}

func inferPowerRange(base Expression, exponent Expression, statsByName map[string]metric.Stat) expressionRange {
	if !exponent.IsConstant() {
		return unknownRange()
	}

	baseRange := inferExpressionRange(base, statsByName)
	if baseRange.min == nil || baseRange.max == nil {
		return unknownRange()
	}

	exponentValue := exponent.Constant()

	if exponentValue == 0 {
		return newKnownRange(1, 1)
	}

	if exponentValue < 0 {
		if !baseRange.isStrictlyPositive() {
			return unknownRange()
		}

		minValue := math.Pow(*baseRange.max, exponentValue)
		maxValue := math.Pow(*baseRange.min, exponentValue)

		return finiteKnownRange(minValue, maxValue)
	}

	if isFractional(exponentValue) {
		if baseRange.mayBeNegative() {
			return unknownRange()
		}

		minValue := math.Pow(*baseRange.min, exponentValue)
		maxValue := math.Pow(*baseRange.max, exponentValue)

		return finiteKnownRange(minValue, maxValue)
	}

	minValue := math.Pow(*baseRange.min, exponentValue)
	maxValue := math.Pow(*baseRange.max, exponentValue)

	if isEvenInteger(exponentValue) && baseRange.mayContainZero() {
		return finiteKnownRange(
			0,
			math.Max(minValue, maxValue),
		)
	}

	return finiteKnownRange(minValue, maxValue)
}

func isEvenInteger(value float64) bool {
	if isFractional(value) {
		return false
	}

	return math.Mod(math.Abs(value), 2) == 0
}

func finiteKnownRange(minValue float64, maxValue float64) expressionRange {
	if math.IsNaN(minValue) || math.IsNaN(maxValue) || math.IsInf(minValue, 0) || math.IsInf(maxValue, 0) {
		return unknownRange()
	}

	if minValue <= maxValue {
		return newKnownRange(minValue, maxValue)
	}

	return newKnownRange(maxValue, minValue)
}

func multiplyBoundsRange(leftMin float64, leftMax float64, rightMin float64, rightMax float64) expressionRange {
	min, max := multiplyBounds(leftMin, leftMax, rightMin, rightMax)
	return newKnownRange(min, max)
}

func multiplyBounds(leftMin float64, leftMax float64, rightMin float64, rightMax float64) (float64, float64) {
	values := []float64{
		leftMin * rightMin,
		leftMin * rightMax,
		leftMax * rightMin,
		leftMax * rightMax,
	}

	min := values[0]
	max := values[0]
	for _, value := range values[1:] {
		min = math.Min(min, value)
		max = math.Max(max, value)
	}

	return min, max
}

func (r expressionRange) mayBeNegative() bool {
	return r.min == nil || *r.min < 0
}

func (r expressionRange) mayContainZero() bool {
	if r.min != nil && *r.min > 0 {
		return false
	}

	if r.max != nil && *r.max < 0 {
		return false
	}

	return true
}

func (r expressionRange) isStrictlyPositive() bool {
	return r.min != nil && *r.min > 0
}
