package metric

import (
	"errors"
	"math"
	"simpleforge/domain/generic"
	"strings"
)

type Stat struct {
	name       generic.Name
	value      generic.Number
	valueRange generic.NumberRange
}

func NewStat(name generic.Name, value float64) (Stat, error) {
	return NewStatWithRange(name, value, math.SmallestNonzeroFloat64, math.MaxFloat64)
}

func NewStatWithRange(name generic.Name, value, min, max float64) (Stat, error) {
	if strings.TrimSpace(name.String()) == "" {
		return Stat{}, errors.New("stat name cannot be empty")
	}

	vrange := generic.NumberRange{
		Min: min,
		Max: max,
	}

	vnumber := generic.Number(value)
	if !vrange.Contains(vnumber) {
		return Stat{}, errors.New("stat name out of range")
	}

	return Stat{
		name:       name,
		value:      vnumber,
		valueRange: vrange,
	}, nil
}

func (s Stat) Name() generic.Name {
	return s.name
}

func (s Stat) IsGTE(other Metric) bool {
	switch o := other.(type) {
	case Stat:
		return s.value >= o.value
	default:
		return false
	}
}

func ReconstituteStat(name generic.Name, stat generic.Number) Stat {
	return Stat{
		name:  name,
		value: stat,
	}
}
