package ranking

import (
	"simpleforge/locallib/localslice"
)

type TermDto struct {
	Factors []FactorDto
}

type NewTermDto struct {
	Factors []NewFactorDto
}

func (t NewTermDto) StatNames() []string {
	stats := localslice.Map(t.Factors, func(f NewFactorDto) string {
		return f.StatName()
	})

	return localslice.Deduplicate(stats)
}

type Term struct {
	factors []Factor
}

func (t Term) Stats() []Stat {
	stats := localslice.Map(t.factors, func(f Factor) Stat {
		return f.Stat()
	})

	return localslice.Deduplicate(stats)
}

func NewTerm(dto NewTermDto) Term {
	return Term{
		factors: localslice.Map(dto.Factors, func(f NewFactorDto) Factor {
			return NewFactor(f)
		}),
	}
}

func (t Term) Factors() []Factor {
	return t.factors
}

func (t Term) Dto() TermDto {
	return TermDto{
		Factors: localslice.Map(t.factors, func(f Factor) FactorDto {
			return f.Dto()
		}),
	}
}

func ReconstituteTerm(dto TermDto) Term {
	return Term{
		factors: localslice.Map(dto.Factors, func(f FactorDto) Factor {
			return ReconstituteFactor(f)
		}),
	}
}
