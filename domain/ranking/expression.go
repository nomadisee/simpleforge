package ranking

import (
	"math"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
	"strings"
)

type NewExpressionDto struct {
	Operator       *OperatorDto
	Args           []NewExpressionDto
	Stat           *string
	StatAggregator *string
	Constant       *float64
}

type ExpressionDto struct {
	Operator       *OperatorDto
	Args           []ExpressionDto
	Stat           *string
	StatAggregator *string
	Constant       *float64
}

type Expression struct {
	operator   *Operator
	args       []Expression
	stat       *Stat
	aggregator *Aggregator
	constant   *float64
}

// domain/ranking/expression.go

func (e *Expression) ReplaceStat(oldName Stat, newName Stat) {
	if e.stat != nil && *e.stat == oldName {
		*e.stat = newName
	}

	for i := range e.args {
		e.args[i].ReplaceStat(oldName, newName)
	}
}

func NewStatExpression(name string, aggregator *string) (Expression, error) {
	var err error

	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return Expression{}, localerr.Validation("ranking formula stat name cannot be empty", "use a name that is neither spaces nor \"\"")
	}

	agg := SumAggregator
	if aggregator != nil {
		agg, err = NewAggregator(*aggregator)
		if err != nil {
			return Expression{}, err
		}
	}

	stat := Stat(trimmedName)
	return Expression{stat: &stat, aggregator: &agg}, nil
}

func NewConstantExpression(value float64) (Expression, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return Expression{}, localerr.Validation("ranking formula constant must be a finite number", "use an integer or floating point number")
	}

	return Expression{constant: &value}, nil
}

func NewOperatorExpression(operator Operator, args []Expression) (Expression, error) {
	if err := validateOperatorArity(operator, len(args)); err != nil {
		return Expression{}, err
	}

	copiedArgs := append([]Expression{}, args...)
	return Expression{
		operator: &operator,
		args:     copiedArgs,
	}, nil
}

func newExpression(dto NewExpressionDto) (Expression, error) {
	present := 0
	if dto.Stat != nil {
		present++
	}
	if dto.Constant != nil {
		present++
	}
	if dto.Operator != nil || len(dto.Args) > 0 {
		present++
	}

	if present != 1 {
		return Expression{}, localerr.Validation(
			"ranking formula expression must contain exactly one of stat, constant, or operator expression",
			"inspect your formula expressions for an expression using of more than one of stat, constant, or operator expression")
	}

	if dto.Stat != nil {
		return NewStatExpression(*dto.Stat, dto.StatAggregator)
	}

	if dto.Constant != nil {
		return NewConstantExpression(*dto.Constant)
	}

	if dto.Operator == nil {
		return Expression{}, localerr.Validation(
			"ranking formula operator expression must include an operator",
			"use an operator like add, subtract, multiply, divide, power, min, or max",
		)
	}

	operator, err := NewOperator(string(*dto.Operator))
	if err != nil {
		return Expression{}, err
	}

	args := make([]Expression, 0, len(dto.Args))
	for _, argDto := range dto.Args {
		arg, err := newExpression(argDto)
		if err != nil {
			return Expression{}, err
		}

		args = append(args, arg)
	}

	return NewOperatorExpression(operator, args)
}

func (e Expression) IsStat() bool {
	return e.stat != nil
}

func (e Expression) IsConstant() bool {
	return e.constant != nil
}

func (e Expression) IsOperator() bool {
	return e.operator != nil
}

func (e Expression) Operator() Operator {
	if e.operator == nil {
		return ""
	}

	return *e.operator
}

func (e Expression) Args() []Expression {
	return append([]Expression{}, e.args...)
}

func (e Expression) Stat() Stat {
	if e.stat == nil {
		return ""
	}

	return *e.stat
}

func (e Expression) Aggregator() *Aggregator {
	return e.aggregator
}

func (e Expression) Constant() float64 {
	if e.constant == nil {
		return 0
	}

	return *e.constant
}

func (e Expression) Stats() []Stat {
	if e.IsStat() {
		return []Stat{*e.stat}
	}

	stats := make([]Stat, 0)
	for _, arg := range e.args {
		stats = append(stats, arg.Stats()...)
	}

	return localslice.Deduplicate(stats)
}

func (e Expression) StatNames() []string {
	return localslice.Map(e.Stats(), func(stat Stat) string {
		return stat.String()
	})
}

func (e Expression) nodeCount() int {
	count := 1
	for _, arg := range e.args {
		count += arg.nodeCount()
	}

	return count
}

func (e Expression) Dto() ExpressionDto {
	if e.IsStat() {
		var aggregator *string

		stat := e.stat.String()

		if e.aggregator != nil {
			agg := e.aggregator.String()
			aggregator = &agg
		}

		return ExpressionDto{Stat: &stat, StatAggregator: aggregator}
	}

	if e.IsConstant() {
		constant := *e.constant
		return ExpressionDto{Constant: &constant}
	}

	operator := e.operator.Dto()
	return ExpressionDto{
		Operator: &operator,
		Args: localslice.Map(e.args, func(arg Expression) ExpressionDto {
			return arg.Dto()
		}),
	}
}

func (e Expression) validate(statsByName map[string]metric.Stat) error {
	return validateExpression(e, statsByName, 1)
}

func validateExpression(e Expression, statsByName map[string]metric.Stat, depth int) error {
	if depth > maxFormulaDepth {
		return localerr.Validationf("ranking formula cannot exceed depth %d", "do some algebra to simplify your formula", maxFormulaDepth)
	}

	if e.IsStat() {
		name := e.Stat().String()
		if _, ok := statsByName[name]; !ok {
			return localerr.Validationf("ranking formula stat %q does not exist", "verify stat name exists", name)
		}

		return nil
	}

	if e.IsConstant() {
		if math.IsNaN(e.Constant()) || math.IsInf(e.Constant(), 0) {
			return localerr.Validation("ranking formula constant must be a finite number", "use an integer or floating point number instead of")
		}

		return nil
	}

	if !e.IsOperator() {
		return localerr.Validation(
			"ranking formula expression must contain exactly one of stat, constant, or operator expression",
			"inspect your formula for usage of more than one of stat, constant, or operator expression",
		)
	}

	if err := validateOperatorArity(e.Operator(), len(e.args)); err != nil {
		return err
	}

	for _, arg := range e.args {
		if err := validateExpression(arg, statsByName, depth+1); err != nil {
			return err
		}
	}

	if e.Operator() == DivideOperator {
		return validateDivideExpression(e, statsByName)
	}

	if e.Operator() == PowerOperator {
		return validatePowerExpression(e, statsByName)
	}

	return nil
}

func validateOperatorArity(operator Operator, argCount int) error {
	if operator.IsVariadic() && argCount < 2 {
		return localerr.Validationf("ranking formula %s expression requires at least two arguments", operator.String())
	}

	if operator.IsBinary() && argCount != 2 {
		return localerr.Validationf("ranking formula %s expression requires exactly two arguments", operator.String())
	}

	return nil
}

func validateDivideExpression(e Expression, statsByName map[string]metric.Stat) error {
	denominator := e.args[1]
	denominatorRange := inferExpressionRange(denominator, statsByName)

	if denominatorRange.mayContainZero() {
		return localerr.Validation("ranking formula divide denominator cannot allow zero values", "use algebra to insulate the denominator from zero or consider changing your stat to disallow 0")
	}

	return nil
}

func validatePowerExpression(e Expression, statsByName map[string]metric.Stat) error {
	base := e.args[0]
	exponent := e.args[1]

	if !exponent.IsConstant() {
		return localerr.Validation("ranking formula power exponent must be a constant", "use a power that is an integer or algebra to simplify your formula")
	}

	exponentValue := exponent.Constant()
	baseRange := inferExpressionRange(base, statsByName)

	if exponentValue < 0 && !baseRange.isStrictlyPositive() {
		return localerr.Validation("ranking formula power base must be strictly positive with a negative exponent", "consider changing your stat to disallow negative values or using algebra to simplify your formula")
	}

	if isFractional(exponentValue) && baseRange.mayBeNegative() {
		return localerr.Validation("ranking formula power base cannot allow negative values with a fractional exponent", "consider changing your stat to disallow negative values or using algebra to simplify your formula")
	}

	return nil
}

func ReconstituteExpression(dto ExpressionDto) Expression {
	if dto.Stat != nil {
		stat := Stat(*dto.Stat)
		aggregator := Aggregator(*dto.StatAggregator)
		return Expression{stat: &stat, aggregator: &aggregator}
	}

	if dto.Constant != nil {
		constant := *dto.Constant
		return Expression{constant: &constant}
	}

	operator := ReconstituteOperator(*dto.Operator)
	args := localslice.Map(dto.Args, func(arg ExpressionDto) Expression {
		return ReconstituteExpression(arg)
	})

	return Expression{
		operator: &operator,
		args:     args,
	}
}

func isFractional(value float64) bool {
	return value != math.Trunc(value)
}
