package ranking

import (
	"math"
	"reflect"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"
	"testing"
)

func ptrFloat(value float64) *float64 {
	return &value
}

func ptrString(value string) *string {
	return &value
}

func ptrOperator(value OperatorDto) *OperatorDto {
	return &value
}

func mustMetricStat(t *testing.T, name string, min float64, max float64) metric.Stat {
	t.Helper()

	stat, err := metric.NewStat(metric.NewStatDto{
		Name:     name,
		MinValue: &min,
		MaxValue: &max,
	})
	if err != nil {
		t.Fatalf("metric.NewStat() error = %v", err)
	}

	return stat
}

func allStatsByName(t *testing.T) map[string]metric.Stat {
	t.Helper()

	return statsByName(
		mustMetricStat(t, "damage", 0, 100),
		mustMetricStat(t, "health", 0, 100),
		mustMetricStat(t, "deaths", 0, 100),
		mustMetricStat(t, "kills", 0, 100),
		mustMetricStat(t, "assists", 0, 100),
		mustMetricStat(t, "positive", 1, 100),
		mustMetricStat(t, "positive_two", 2, 10),
		mustMetricStat(t, "small_positive", 1, 2),
		mustMetricStat(t, "smaller_positive", 1, 1),
		mustMetricStat(t, "zero_to_five", 0, 5),
		mustMetricStat(t, "negative", -10, -1),
		mustMetricStat(t, "negative_to_positive", -3, 2),
		mustMetricStat(t, "negative_to_positive_small", -1, 1),
	)
}

func statsByName(stats ...metric.Stat) map[string]metric.Stat {
	result := map[string]metric.Stat{}
	for _, stat := range stats {
		result[stat.Name().String()] = stat
	}

	return result
}

func statExpr(name string) NewExpressionDto {
	return NewExpressionDto{Stat: ptrString(name)}
}

func constExpr(value float64) NewExpressionDto {
	return NewExpressionDto{Constant: ptrFloat(value)}
}

func opExpr(operator Operator, args ...NewExpressionDto) NewExpressionDto {
	dto := OperatorDto(operator)
	return NewExpressionDto{Operator: ptrOperator(dto), Args: args}
}

func unsupportedOpExpr(operator string, args ...NewExpressionDto) NewExpressionDto {
	dto := OperatorDto(operator)
	return NewExpressionDto{Operator: ptrOperator(dto), Args: args}
}

func assertValidationError(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatalf("error = nil, want validation error")
	}

	if !localerr.Is(err, localerr.KindValidation) {
		t.Fatalf("error = %v, want validation error", err)
	}
}

func assertNewFormulaResult(t *testing.T, root NewExpressionDto, wantErr bool) Formula {
	t.Helper()

	formula, err := NewFormula(NewFormulaDto{Root: root}, allStatsByName(t))
	if wantErr {
		assertValidationError(t, err)
		return Formula{}
	}

	if err != nil {
		t.Fatalf("NewFormula() error = %v", err)
	}

	return formula
}

func TestNewFormulaValidatesExpressionShape(t *testing.T) {
	tests := []struct {
		name    string
		root    NewExpressionDto
		wantErr bool
	}{
		{name: "accepts single stat formula", root: statExpr("damage")},
		{name: "accepts constant only formula", root: constExpr(1)},
		{name: "accepts operator expression", root: opExpr(AddOperator, statExpr("damage"), constExpr(1))},
		{name: "rejects empty expression", root: NewExpressionDto{}, wantErr: true},
		{name: "rejects mixed stat and constant", root: NewExpressionDto{Stat: ptrString("damage"), Constant: ptrFloat(1)}, wantErr: true},
		{name: "rejects mixed operator and stat", root: NewExpressionDto{Operator: ptrOperator(OperatorDto(AddOperator)), Args: []NewExpressionDto{statExpr("damage"), constExpr(1)}, Stat: ptrString("damage")}, wantErr: true},
		{name: "rejects mixed args and constant", root: NewExpressionDto{Args: []NewExpressionDto{statExpr("damage"), constExpr(1)}, Constant: ptrFloat(1)}, wantErr: true},
		{name: "rejects args without operator", root: NewExpressionDto{Args: []NewExpressionDto{statExpr("damage"), constExpr(1)}}, wantErr: true},
		{name: "rejects nil operator with args", root: NewExpressionDto{Operator: nil, Args: []NewExpressionDto{statExpr("damage"), constExpr(1)}}, wantErr: true},
		{name: "rejects empty stat name", root: statExpr("   "), wantErr: true},
		{name: "rejects unknown stat", root: statExpr("healing"), wantErr: true},
		{name: "rejects unsupported operator", root: unsupportedOpExpr("log", statExpr("damage"), constExpr(2)), wantErr: true},
		{name: "rejects NaN constant", root: constExpr(math.NaN()), wantErr: true},
		{name: "rejects positive infinity constant", root: constExpr(math.Inf(1)), wantErr: true},
		{name: "rejects negative infinity constant", root: constExpr(math.Inf(-1)), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertNewFormulaResult(t, tt.root, tt.wantErr)
		})
	}
}

func TestNewFormulaRequiresStatMetadata(t *testing.T) {
	_, err := NewFormula(NewFormulaDto{Root: statExpr("damage")}, nil)
	assertValidationError(t, err)
}

func TestNewFormulaValidatesOperatorArity(t *testing.T) {
	tests := []struct {
		name    string
		root    NewExpressionDto
		wantErr bool
	}{
		{name: "add rejects zero args", root: opExpr(AddOperator), wantErr: true},
		{name: "add rejects one arg", root: opExpr(AddOperator, statExpr("damage")), wantErr: true},
		{name: "add accepts two args", root: opExpr(AddOperator, statExpr("damage"), constExpr(1))},
		{name: "add accepts more than two args", root: opExpr(AddOperator, statExpr("damage"), statExpr("kills"), constExpr(1))},
		{name: "multiply rejects zero args", root: opExpr(MultiplyOperator), wantErr: true},
		{name: "multiply rejects one arg", root: opExpr(MultiplyOperator, statExpr("damage")), wantErr: true},
		{name: "multiply accepts two args", root: opExpr(MultiplyOperator, statExpr("damage"), constExpr(2))},
		{name: "multiply accepts more than two args", root: opExpr(MultiplyOperator, statExpr("damage"), statExpr("kills"), constExpr(2))},
		{name: "min rejects one arg", root: opExpr(MinOperator, statExpr("damage")), wantErr: true},
		{name: "min accepts two args", root: opExpr(MinOperator, statExpr("damage"), statExpr("kills"))},
		{name: "min accepts more than two args", root: opExpr(MinOperator, statExpr("damage"), statExpr("kills"), statExpr("assists"))},
		{name: "max rejects one arg", root: opExpr(MaxOperator, statExpr("damage")), wantErr: true},
		{name: "max accepts two args", root: opExpr(MaxOperator, statExpr("damage"), statExpr("kills"))},
		{name: "max accepts more than two args", root: opExpr(MaxOperator, statExpr("damage"), statExpr("kills"), statExpr("assists"))},
		{name: "subtract rejects one arg", root: opExpr(SubtractOperator, statExpr("damage")), wantErr: true},
		{name: "subtract rejects three args", root: opExpr(SubtractOperator, statExpr("damage"), constExpr(1), constExpr(2)), wantErr: true},
		{name: "subtract accepts two args", root: opExpr(SubtractOperator, statExpr("damage"), constExpr(2))},
		{name: "divide rejects one arg", root: opExpr(DivideOperator, statExpr("damage")), wantErr: true},
		{name: "divide rejects three args", root: opExpr(DivideOperator, statExpr("damage"), constExpr(1), constExpr(2)), wantErr: true},
		{name: "divide accepts two args with safe denominator", root: opExpr(DivideOperator, statExpr("damage"), constExpr(2))},
		{name: "power rejects one arg", root: opExpr(PowerOperator, statExpr("damage")), wantErr: true},
		{name: "power rejects three args", root: opExpr(PowerOperator, statExpr("damage"), constExpr(2), constExpr(3)), wantErr: true},
		{name: "power accepts two args", root: opExpr(PowerOperator, statExpr("damage"), constExpr(2))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertNewFormulaResult(t, tt.root, tt.wantErr)
		})
	}
}

func TestNewFormulaValidatesDivideByZeroRisk(t *testing.T) {
	tests := []struct {
		name    string
		root    NewExpressionDto
		wantErr bool
	}{
		{name: "rejects zero constant denominator", root: opExpr(DivideOperator, statExpr("health"), constExpr(0)), wantErr: true},
		{name: "allows positive constant denominator", root: opExpr(DivideOperator, statExpr("health"), constExpr(2))},
		{name: "allows negative constant denominator", root: opExpr(DivideOperator, statExpr("health"), constExpr(-2))},
		{name: "rejects direct stat denominator that can be zero", root: opExpr(DivideOperator, statExpr("health"), statExpr("deaths")), wantErr: true},
		{name: "allows direct strictly positive stat denominator", root: opExpr(DivideOperator, statExpr("health"), statExpr("positive"))},
		{name: "allows deaths plus one denominator", root: opExpr(DivideOperator, statExpr("health"), opExpr(AddOperator, statExpr("deaths"), constExpr(1)))},
		{name: "rejects subtract denominator that can contain zero", root: opExpr(DivideOperator, statExpr("health"), opExpr(SubtractOperator, statExpr("deaths"), constExpr(1))), wantErr: true},
		{name: "allows subtract denominator that stays positive", root: opExpr(DivideOperator, statExpr("health"), opExpr(SubtractOperator, statExpr("positive_two"), statExpr("smaller_positive")))},
		{name: "rejects multiply denominator that can contain zero", root: opExpr(DivideOperator, statExpr("health"), opExpr(MultiplyOperator, statExpr("negative_to_positive_small"), statExpr("positive"))), wantErr: true},
		{name: "allows multiply denominator that stays positive", root: opExpr(DivideOperator, statExpr("health"), opExpr(MultiplyOperator, statExpr("positive_two"), statExpr("small_positive")))},
		{name: "rejects min denominator that can contain zero", root: opExpr(DivideOperator, statExpr("health"), opExpr(MinOperator, statExpr("positive_two"), statExpr("zero_to_five"))), wantErr: true},
		{name: "allows min denominator that stays positive", root: opExpr(DivideOperator, statExpr("health"), opExpr(MinOperator, statExpr("positive_two"), statExpr("positive")))},
		{name: "rejects max denominator that can contain zero", root: opExpr(DivideOperator, statExpr("health"), opExpr(MaxOperator, statExpr("negative"), statExpr("zero_to_five"))), wantErr: true},
		{name: "allows max denominator that stays positive", root: opExpr(DivideOperator, statExpr("health"), opExpr(MaxOperator, statExpr("positive_two"), statExpr("zero_to_five")))},
		{name: "rejects power denominator crossing zero after even power", root: opExpr(DivideOperator, statExpr("health"), opExpr(PowerOperator, statExpr("negative_to_positive"), constExpr(2))), wantErr: true},
		{name: "allows power denominator when base is strictly positive", root: opExpr(DivideOperator, statExpr("health"), opExpr(PowerOperator, statExpr("positive"), constExpr(2)))},
		{name: "rejects expression using correct even-power max bound", root: opExpr(DivideOperator, statExpr("health"), opExpr(SubtractOperator, constExpr(5), opExpr(PowerOperator, statExpr("negative_to_positive"), constExpr(2)))), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertNewFormulaResult(t, tt.root, tt.wantErr)
		})
	}
}

func TestNewFormulaValidatesPowerRangeRisk(t *testing.T) {
	tests := []struct {
		name    string
		root    NewExpressionDto
		wantErr bool
	}{
		{name: "allows zero exponent over zero base", root: opExpr(PowerOperator, statExpr("deaths"), constExpr(0))},
		{name: "allows positive integer exponent when base can be zero", root: opExpr(PowerOperator, statExpr("deaths"), constExpr(2))},
		{name: "allows positive integer exponent when base can be negative", root: opExpr(PowerOperator, statExpr("negative"), constExpr(2))},
		{name: "allows positive odd integer exponent when base can be negative", root: opExpr(PowerOperator, statExpr("negative"), constExpr(3))},
		{name: "rejects negative exponent when base can be zero", root: opExpr(PowerOperator, statExpr("deaths"), constExpr(-1)), wantErr: true},
		{name: "rejects negative exponent when base can be negative", root: opExpr(PowerOperator, statExpr("negative"), constExpr(-1)), wantErr: true},
		{name: "allows negative exponent when base is strictly positive", root: opExpr(PowerOperator, statExpr("positive"), constExpr(-1))},
		{name: "rejects negative fractional exponent when base min is zero", root: opExpr(PowerOperator, statExpr("deaths"), constExpr(-0.5)), wantErr: true},
		{name: "rejects negative fractional exponent when base can be negative", root: opExpr(PowerOperator, statExpr("negative"), constExpr(-0.5)), wantErr: true},
		{name: "allows negative fractional exponent when base is strictly positive", root: opExpr(PowerOperator, statExpr("positive"), constExpr(-0.5))},
		{name: "rejects fractional exponent when base can be negative", root: opExpr(PowerOperator, statExpr("negative"), constExpr(0.5)), wantErr: true},
		{name: "allows fractional exponent when base min is zero", root: opExpr(PowerOperator, statExpr("deaths"), constExpr(0.5))},
		{name: "allows fractional exponent when base is positive", root: opExpr(PowerOperator, statExpr("positive"), constExpr(0.5))},
		{name: "allows negative exponent over deaths plus one", root: opExpr(PowerOperator, opExpr(AddOperator, statExpr("deaths"), constExpr(1)), constExpr(-1))},
		{name: "rejects negative exponent over expression that can still be zero", root: opExpr(PowerOperator, opExpr(SubtractOperator, statExpr("deaths"), constExpr(1)), constExpr(-1)), wantErr: true},
		{name: "rejects fractional exponent over expression that can be negative", root: opExpr(PowerOperator, opExpr(SubtractOperator, statExpr("deaths"), constExpr(50)), constExpr(0.5)), wantErr: true},
		{name: "allows fractional exponent over expression that stays non-negative", root: opExpr(PowerOperator, opExpr(AddOperator, statExpr("deaths"), constExpr(1)), constExpr(0.5))},
		{name: "rejects non-constant exponent", root: opExpr(PowerOperator, statExpr("positive"), statExpr("positive")), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertNewFormulaResult(t, tt.root, tt.wantErr)
		})
	}
}

func TestNewFormulaValidatesDepthLimit(t *testing.T) {
	root := constExpr(1)
	for i := 0; i < maxFormulaDepth; i++ {
		root = opExpr(AddOperator, root, constExpr(1))
	}

	assertNewFormulaResult(t, root, true)
}

func TestNewFormulaAllowsDepthAtLimit(t *testing.T) {
	root := constExpr(1)
	for i := 1; i < maxFormulaDepth; i++ {
		root = opExpr(AddOperator, root, constExpr(1))
	}

	assertNewFormulaResult(t, root, false)
}

func TestNewFormulaValidatesNodeLimit(t *testing.T) {
	args := make([]NewExpressionDto, 0, maxFormulaNodes)
	for i := 0; i < maxFormulaNodes; i++ {
		args = append(args, constExpr(1))
	}

	assertNewFormulaResult(t, opExpr(AddOperator, args...), true)
}

func TestNewFormulaAllowsNodeCountAtLimit(t *testing.T) {
	args := make([]NewExpressionDto, 0, maxFormulaNodes-1)
	for i := 0; i < maxFormulaNodes-1; i++ {
		args = append(args, constExpr(1))
	}

	assertNewFormulaResult(t, opExpr(AddOperator, args...), false)
}

func TestFormulaStatsStatNamesAndDto(t *testing.T) {
	formula := assertNewFormulaResult(t,
		opExpr(
			AddOperator,
			statExpr("damage"),
			statExpr("kills"),
			statExpr("damage"),
			opExpr(MultiplyOperator, statExpr("assists"), constExpr(2)),
		),
		false,
	)

	stats := formula.Stats()
	if len(stats) != 3 {
		t.Fatalf("len(Stats()) = %d, want 3", len(stats))
	}

	wantStats := []string{"damage", "kills", "assists"}
	if !reflect.DeepEqual(formula.StatNames(), wantStats) {
		t.Fatalf("FormulaStatNames() = %+v, want %+v", formula.StatNames(), wantStats)
	}

	dto := formula.Dto()
	if dto.Root.Operator == nil || string(*dto.Root.Operator) != AddOperator.String() {
		t.Fatalf("Dto().Root.Operator = %+v, want add", dto.Root.Operator)
	}

	reconstituted := ReconstituteFormula(dto)
	if reconstituted.Root().Operator() != AddOperator {
		t.Fatalf("ReconstituteFormula().Root().Operator() = %q, want add", reconstituted.Root().Operator())
	}

	if !reflect.DeepEqual(reconstituted.StatNames(), wantStats) {
		t.Fatalf("ReconstituteFormula().FormulaStatNames() = %+v, want %+v", reconstituted.StatNames(), wantStats)
	}
}

func TestNewFormulaDtoStatNames(t *testing.T) {
	dto := NewFormulaDto{Root: opExpr(AddOperator, statExpr("damage"), statExpr("kills"), statExpr("damage"))}
	want := []string{"damage", "kills"}

	if !reflect.DeepEqual(dto.StatNames(), want) {
		t.Fatalf("NewFormulaDto.FormulaStatNames() = %+v, want %+v", dto.StatNames(), want)
	}
}

func TestNewFormulaDtoStatNamesReturnsNilForInvalidDto(t *testing.T) {
	dto := NewFormulaDto{Root: NewExpressionDto{}}
	if dto.StatNames() != nil {
		t.Fatalf("NewFormulaDto.FormulaStatNames() = %+v, want nil", dto.StatNames())
	}
}
