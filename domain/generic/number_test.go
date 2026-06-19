package generic

import "testing"

func TestNumberOrdinalExposesComparableFloatValue(t *testing.T) {
	if Number(12.5).Ordinal() != 12.5 {
		t.Fatalf("Ordinal() = %v, want 12.5", Number(12.5).Ordinal())
	}
}
