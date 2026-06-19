package localslice

import "testing"

func TestSliceBuildsSliceFromVariadicItems(t *testing.T) {
	got := Slice("a", "b")
	assertEqual(t, got, []string{"a", "b"})
}

func TestHasReportsWhetherItemExists(t *testing.T) {
	if !Has([]string{"a", "b"}, "b") {
		t.Fatalf("Has() = false, want true")
	}
	if Has([]string{"a", "b"}, "c") {
		t.Fatalf("Has() = true, want false")
	}
}

func TestContainsAllRequiresEveryRequestedItem(t *testing.T) {
	if !ContainsAll([]string{"a", "b", "c"}, []string{"a", "c"}) {
		t.Fatalf("ContainsAll() = false, want true")
	}
	if ContainsAll([]string{"a", "b"}, []string{"a", "c"}) {
		t.Fatalf("ContainsAll() = true, want false")
	}
}

func TestMissingReturnsRequestedItemsNotPresent(t *testing.T) {
	got := Missing([]string{"a", "b"}, []string{"b", "c", "d"})
	assertEqual(t, got, []string{"c", "d"})
}

func TestAssertEqualIsOrderSensitive(t *testing.T) {
	if !AssertEqual([]int{1, 2}, []int{1, 2}) {
		t.Fatalf("AssertEqual() = false, want true")
	}
	if AssertEqual([]int{1, 2}, []int{2, 1}) {
		t.Fatalf("AssertEqual() = true for different order")
	}
	if AssertEqual([]int{1}, []int{1, 2}) {
		t.Fatalf("AssertEqual() = true for different lengths")
	}
}

func TestFilterPreservesMatchingItemsInOrder(t *testing.T) {
	got := Filter([]int{1, 2, 3, 4}, func(i int) bool { return i%2 == 0 })
	assertEqual(t, got, []int{2, 4})
}

func TestMapTransformsItemsInOrder(t *testing.T) {
	got := Map([]int{1, 2, 3}, func(i int) string { return string(rune('a' + i - 1)) })
	assertEqual(t, got, []string{"a", "b", "c"})
}

func TestDeduplicateKeepsFirstOccurrenceOrder(t *testing.T) {
	got := Deduplicate([]string{"a", "b", "a", "c", "b"})
	assertEqual(t, got, []string{"a", "b", "c"})
}

func TestHasDuplicateReportsRepeatedItems(t *testing.T) {
	if !HasDuplicate([]string{"a", "b", "a"}) {
		t.Fatalf("HasDuplicate() = false, want true")
	}
	if HasDuplicate([]string{"a", "b", "c"}) {
		t.Fatalf("HasDuplicate() = true, want false")
	}
}

func TestFlattenConcatenatesNestedSlices(t *testing.T) {
	got := Flatten([][]int{{1, 2}, {}, {3}})
	assertEqual(t, got, []int{1, 2, 3})
}

func TestIntersectKeepsItemsFromFirstSliceThatExistInSecond(t *testing.T) {
	got := Intersect([]string{"a", "b", "a", "c"}, []string{"a", "c"})
	assertEqual(t, got, []string{"a", "a", "c"})
}

func TestIntSeq1NBuildsOneBasedSequence(t *testing.T) {
	assertEqual(t, IntSeq1N(0), []int{})
	assertEqual(t, IntSeq1N(4), []int{1, 2, 3, 4})
}

func assertEqual[T comparable](t *testing.T, got, want []T) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d; got %#v want %#v", len(got), len(want), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("[%d] = %#v, want %#v; got %#v want %#v", i, got[i], want[i], got, want)
		}
	}
}
