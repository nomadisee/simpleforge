package ranking

type FactorDto struct {
	Coefficient float64
	Stat        string
	Exponent    float64
}

type NewFactorDto struct {
	Coefficient *float64
	Stat        string
	Exponent    *float64
}

func (f NewFactorDto) StatName() string {
	return f.Stat
}

type Factor struct {
	coefficient float64
	stat        Stat
	exponent    float64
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
		stat:        Stat(dto.Stat),
		exponent:    exponent,
	}
}

func (f Factor) Coefficient() float64 {
	return f.coefficient
}

func (f Factor) Stat() Stat {
	return f.stat
}

func (f Factor) Exponent() float64 {
	return f.exponent
}

func (f Factor) Dto() FactorDto {
	return FactorDto{
		Coefficient: f.coefficient,
		Stat:        f.stat.String(),
		Exponent:    f.exponent,
	}
}

func ReconstituteFactor(dto FactorDto) Factor {
	return Factor{
		coefficient: dto.Coefficient,
		stat:        Stat(dto.Stat),
		exponent:    dto.Exponent,
	}
}
