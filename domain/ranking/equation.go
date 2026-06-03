package ranking

import (
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"
)

type NewEquationDto struct {
	Terms []NewTermDto
}

type EquationDto struct {
	Terms []TermDto
}

type Equation struct {
	terms []Term
}

func NewEquation(dto NewEquationDto) Equation {
	return Equation{
		terms: localslice.Map(dto.Terms, func(t NewTermDto) Term {
			return NewTerm(t)
		}),
	}
}

func (e Equation) Stats() []metric.Stat {
	stats := localslice.Flatten(
		localslice.Map(
			e.terms,
			func(t Term) []metric.Stat {
				return t.Stats()
			},
		),
	)

	return localslice.RemoveDuplicates(stats)
}

func (e Equation) Dto() EquationDto {
	return EquationDto{
		Terms: localslice.Map(e.terms, func(t Term) TermDto {
			return t.Dto()
		}),
	}
}

func ReconstituteEquation(dto EquationDto) Equation {
	return Equation{
		terms: localslice.Map(dto.Terms, func(t TermDto) Term {
			return ReconstituteTerm(t)
		}),
	}
}
