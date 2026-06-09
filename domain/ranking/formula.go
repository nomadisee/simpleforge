package ranking

import (
	"simpleforge/locallib/localslice"
)

type NewFormulaDto struct {
	Terms []NewTermDto
}

type FormulaDto struct {
	Terms []TermDto
}

func (e NewFormulaDto) StatNames() []string {
	stats := localslice.Flatten(
		localslice.Map(
			e.Terms,
			func(t NewTermDto) []string {
				return t.StatNames()
			},
		),
	)

	return localslice.Deduplicate(stats)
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

func (e Formula) Terms() []Term {
	return e.terms
}

func (e Formula) Stats() []Stat {
	stats := localslice.Flatten(
		localslice.Map(
			e.terms,
			func(t Term) []Stat {
				return t.Stats()
			},
		),
	)

	return localslice.Deduplicate(stats)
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
