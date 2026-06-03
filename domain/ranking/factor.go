package ranking

import "simpleforge/domain/metric"

type FactorDto struct {
	Coefficient float64
	Stat        metric.Stat
	Exponent    float64
}

type NewFactorDto struct {
	Coefficient *float64
	Stat        metric.Stat
	Exponent    *float64
}

type Factor struct {
	coefficient float64
	stat        metric.Stat
	exponent    float64
}

func (f Factor) Stat() metric.Stat {
	return f.stat
}

func NewFactor(dto NewFactorDto) Factor {
	var coefficient float64
	var exponent float64

	if dto.Coefficient == nil {
		coefficient = 1
	} else {
		coefficient = *dto.Coefficient
	}

	if dto.Exponent == nil {
		exponent = 1
	} else {
		exponent = *dto.Exponent
	}

	return Factor{
		coefficient: coefficient,
		stat:        dto.Stat,
		exponent:    exponent,
	}
}

func (f Factor) Dto() FactorDto {
	return FactorDto{
		Coefficient: f.coefficient,
		Stat:        f.stat,
		Exponent:    f.exponent,
	}
}

func ReconstituteFactor(dto FactorDto) Factor {
	return Factor{
		coefficient: dto.Coefficient,
		stat:        dto.Stat,
		exponent:    dto.Exponent,
	}
}
