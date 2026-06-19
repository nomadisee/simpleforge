package generic

import "testing"

func TestNameDetectsEmptyDisplayNamesAfterTrimming(t *testing.T) {
	if !Name("   ").IsEmpty() {
		t.Fatalf("blank name should be empty")
	}
	if Name(" player ").IsEmpty() {
		t.Fatalf("non-blank name should not be empty")
	}
	if Name(" player ").String() != " player " {
		t.Fatalf("String() should preserve display value")
	}
}
