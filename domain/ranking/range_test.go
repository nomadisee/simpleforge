package ranking

import (
	"math"
	"testing"
)

func TestExpressionRangeClassifiesZeroRiskConservatively(t *testing.T) {
	if newKnownRange(1, 10).mayContainZero() {
		t.Fatalf("positive range should not contain zero")
	}
	if newKnownRange(-10, -1).mayContainZero() {
		t.Fatalf("negative range should not contain zero")
	}
	if !newKnownRange(-1, 1).mayContainZero() {
		t.Fatalf("cross-zero range should contain zero")
	}
	if !unknownRange().mayContainZero() {
		t.Fatalf("unknown range should be treated as possibly containing zero")
	}
}

func TestExpressionRangeClassifiesNegativeRiskConservatively(t *testing.T) {
	if newKnownRange(0, 10).mayBeNegative() {
		t.Fatalf("non-negative range should not be negative")
	}
	if !newKnownRange(-1, 10).mayBeNegative() {
		t.Fatalf("range with negative min should be negative")
	}
	if !unknownRange().mayBeNegative() {
		t.Fatalf("unknown range should be treated as possibly negative")
	}
}

func TestMultiplyBoundsHandlesMixedSigns(t *testing.T) {
	min, max := multiplyBounds(-2, 3, -5, 7)
	if min != -15 || max != 21 {
		t.Fatalf("multiplyBounds() = (%v,%v), want (-15,21)", min, max)
	}
}

func TestFiniteKnownRangeNormalizesOrderAndRejectsInvalidResults(t *testing.T) {
	r := finiteKnownRange(10, -2)
	if r.min == nil || r.max == nil || *r.min != -2 || *r.max != 10 {
		t.Fatalf("finiteKnownRange() = %#v, want [-2,10]", r)
	}
	if finiteKnownRange(math.NaN(), 1).min != nil {
		t.Fatalf("finiteKnownRange(NaN) should be unknown")
	}
}
