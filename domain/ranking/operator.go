package ranking

import (
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
)

type Operator string

type OperatorDto string

const (
	AddOperator      Operator = "add"
	SubtractOperator Operator = "subtract"
	MultiplyOperator Operator = "multiply"
	DivideOperator   Operator = "divide"
	PowerOperator    Operator = "power"
	MinOperator      Operator = "min"
	MaxOperator      Operator = "max"
)

var operators = []Operator{
	AddOperator,
	SubtractOperator,
	MultiplyOperator,
	DivideOperator,
	PowerOperator,
	MinOperator,
	MaxOperator,
}

func NewOperator(s string) (Operator, error) {
	operator := Operator(s)
	if !localslice.Has(operators, operator) {
		return "", localerr.Validationf("ranking formula operator %q is not supported", "use one of add, subtract, multiply, divide, power, min, or max", s)
	}

	return operator, nil
}

func ReconstituteOperator(dto OperatorDto) Operator {
	return Operator(dto)
}

func (o Operator) String() string {
	return string(o)
}

func (o Operator) Dto() OperatorDto {
	return OperatorDto(o)
}

func (o Operator) IsVariadic() bool {
	return o == AddOperator || o == MultiplyOperator || o == MinOperator || o == MaxOperator
}

func (o Operator) IsBinary() bool {
	return o == SubtractOperator || o == DivideOperator || o == PowerOperator
}
