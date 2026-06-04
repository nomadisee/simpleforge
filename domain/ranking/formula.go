package ranking

import (
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"
)

type NewFormulaDto struct {
	Terms []NewTermDto
}

type FormulaDto struct {
	Terms []TermDto
}

type Formula struct {
	terms []Term
}

func NewFormula(dto NewFormulaDto) Formula {
	return Formula{
		terms: localslice.Map(dto.Terms, func(t NewTermDto) Term {
			return NewTerm(t)
		}),
	}
}

func (e Formula) Stats() []metric.Stat {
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

func (e Formula) Dto() FormulaDto {
	return FormulaDto{
		Terms: localslice.Map(e.terms, func(t Term) TermDto {
			return t.Dto()
		}),
	}
}

func ReconstituteFormula(dto FormulaDto) Formula {
	return Formula{
		terms: localslice.Map(dto.Terms, func(t TermDto) Term {
			return ReconstituteTerm(t)
		}),
	}
}
