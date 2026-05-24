package generic

type Number float64

func (n Number) Ordinal() float64 {
	return float64(n)
}
