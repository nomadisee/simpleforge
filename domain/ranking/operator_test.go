package ranking

import (
	"simpleforge/locallib/lerr"
	"testing"
)

func TestNewOperatorSupportsFormulaLanguage(t *testing.T) {
	tests := []struct {
		name, value      string
		want             Operator
		variadic, binary bool
		wantErr          bool
	}{
		{name: "add", value: "add", want: AddOperator, variadic: true},
		{name: "subtract", value: "subtract", want: SubtractOperator, binary: true},
		{name: "multiply", value: "multiply", want: MultiplyOperator, variadic: true},
		{name: "divide", value: "divide", want: DivideOperator, binary: true},
		{name: "power", value: "power", want: PowerOperator, binary: true},
		{name: "min", value: "min", want: MinOperator, variadic: true},
		{name: "max", value: "max", want: MaxOperator, variadic: true},
		{name: "rejects unsupported", value: "log", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			operator, err := NewOperator(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewOperator() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if !lerr.Is(err, lerr.KindValidation) {
					t.Fatalf("error kind = %v, want validation", err)
				}
				return
			}
			if operator != tt.want || operator.String() != tt.value || operator.Dto() != OperatorDto(tt.value) {
				t.Fatalf("operator = %q, want %q", operator, tt.want)
			}
			if operator.IsVariadic() != tt.variadic || operator.IsBinary() != tt.binary {
				t.Fatalf("operator predicates variadic=%v binary=%v, want %v/%v", operator.IsVariadic(), operator.IsBinary(), tt.variadic, tt.binary)
			}
		})
	}
}
