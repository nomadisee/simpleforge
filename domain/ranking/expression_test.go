package ranking

import (
	"math"
	"testing"
)

func TestExpressionConstructorsClassifyNodeKinds(t *testing.T) {
	stat, err := NewStatExpression(" kills ", nil)
	if err != nil {
		t.Fatalf("NewStatExpression() error = %v", err)
	}
	if !stat.IsStat() || stat.Stat().String() != "kills" || stat.IsConstant() || stat.IsOperator() {
		t.Fatalf("stat expression classified incorrectly: %#v", stat.Dto())
	}

	constant, err := NewConstantExpression(2.5)
	if err != nil {
		t.Fatalf("NewConstantExpression() error = %v", err)
	}
	if !constant.IsConstant() || constant.Constant() != 2.5 || constant.IsStat() || constant.IsOperator() {
		t.Fatalf("constant expression classified incorrectly: %#v", constant.Dto())
	}

	operator, err := NewOperatorExpression(AddOperator, []Expression{stat, constant})
	if err != nil {
		t.Fatalf("NewOperatorExpression() error = %v", err)
	}
	if !operator.IsOperator() || operator.Operator() != AddOperator || len(operator.Args()) != 2 {
		t.Fatalf("operator expression classified incorrectly: %#v", operator.Dto())
	}
}

func TestExpressionConstructorsRejectInvalidPrimitiveValues(t *testing.T) {
	if _, err := NewStatExpression("   ", nil); err == nil {
		t.Fatalf("NewStatExpression() error = nil, want error")
	}
	if _, err := NewConstantExpression(math.NaN()); err == nil {
		t.Fatalf("NewConstantExpression(NaN) error = nil, want error")
	}
	if _, err := NewConstantExpression(math.Inf(1)); err == nil {
		t.Fatalf("NewConstantExpression(Inf) error = nil, want error")
	}
}

func TestExpressionDtoRoundTripPreservesTreeShape(t *testing.T) {
	statName := "kills"
	constant := 2.0
	operator := OperatorDto(AddOperator)
	dto := ExpressionDto{Operator: &operator, Args: []ExpressionDto{{Stat: &statName}, {Constant: &constant}}}
	expression := ReconstituteExpression(dto)
	got := expression.Dto()
	if got.Operator == nil || *got.Operator != operator || len(got.Args) != 2 || got.Args[0].Stat == nil || *got.Args[0].Stat != statName || got.Args[1].Constant == nil || *got.Args[1].Constant != constant {
		t.Fatalf("round trip dto = %#v, want %#v", got, dto)
	}
}

func TestExpressionArgsReturnsDefensiveCopyOfChildrenSlice(t *testing.T) {
	left, _ := NewStatExpression("kills", nil)
	right, _ := NewConstantExpression(1)
	expression, err := NewOperatorExpression(AddOperator, []Expression{left, right})
	if err != nil {
		t.Fatalf("NewOperatorExpression() error = %v", err)
	}
	args := expression.Args()
	args[0] = right
	if expression.Args()[0].Stat().String() != "kills" {
		t.Fatalf("Args() allowed caller to replace child expression")
	}
}
