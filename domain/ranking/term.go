package ranking

import (
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"
)

type TermDto struct {
	Factors []FactorDto
}

type NewTermDto struct {
	Factors []NewFactorDto
}

type Term struct {
	factors []Factor
}

func (t Term) Stats() []metric.Stat {
	stats := localslice.Map(t.factors, func(f Factor) metric.Stat {
		return f.Stat()
	})

	return localslice.RemoveDuplicates(stats)
}

func NewTerm(dto NewTermDto) Term {
	return Term{
		factors: localslice.Map(dto.Factors, func(f NewFactorDto) Factor {
			return NewFactor(f)
		}),
	}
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
