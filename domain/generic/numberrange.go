package generic

type NumberRange struct {
	Min float64
	Max float64
}

func (nr NumberRange) Contains(n Number) bool {
	return float64(n) >= nr.Min && float64(n) <= nr.Max
}
