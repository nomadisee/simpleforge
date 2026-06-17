package planner

import (
	"simpleforge/cmd/simpleforge/loader"
	"testing"
)

func TestUpDefaultPlansNextPendingOnly(t *testing.T) {
	plan, err := Up(migrations(), map[string]bool{"001": true}, false, "")
	if err != nil {
		t.Fatalf("Up returned error: %v", err)
	}
	assertVersions(t, plan.Migrations, "002")
}

func TestUpAllPlansAllPending(t *testing.T) {
	plan, err := Up(migrations(), map[string]bool{"001": true}, true, "")
	if err != nil {
		t.Fatalf("Up returned error: %v", err)
	}
	assertVersions(t, plan.Migrations, "002", "003")
}

func TestUpVersionPlansThroughVersionInclusive(t *testing.T) {
	plan, err := Up(migrations(), map[string]bool{"001": true}, false, "003")
	if err != nil {
		t.Fatalf("Up returned error: %v", err)
	}
	assertVersions(t, plan.Migrations, "002", "003")
}

func TestUpVersionMissingFails(t *testing.T) {
	_, err := Up(migrations(), map[string]bool{}, false, "999")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestUpAlreadyCurrentReturnsEmptyPlan(t *testing.T) {
	plan, err := Up(migrations(), map[string]bool{"001": true, "002": true, "003": true}, true, "")
	if err != nil {
		t.Fatalf("Up returned error: %v", err)
	}
	assertVersions(t, plan.Migrations)
}

func TestDownDefaultPlansLatestAppliedOnly(t *testing.T) {
	plan, err := Down(migrations(), map[string]bool{"001": true, "002": true, "003": true}, "")
	if err != nil {
		t.Fatalf("Down returned error: %v", err)
	}
	assertVersions(t, plan.Migrations, "003")
}

func TestDownVersionPlansThroughVersionInclusive(t *testing.T) {
	plan, err := Down(migrations(), map[string]bool{"001": true, "002": true, "003": true}, "002")
	if err != nil {
		t.Fatalf("Down returned error: %v", err)
	}
	assertVersions(t, plan.Migrations, "003", "002")
}

func TestDownVersionMissingFails(t *testing.T) {
	_, err := Down(migrations(), map[string]bool{"001": true}, "999")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDownNoAppliedReturnsEmptyPlan(t *testing.T) {
	plan, err := Down(migrations(), map[string]bool{}, "")
	if err != nil {
		t.Fatalf("Down returned error: %v", err)
	}
	assertVersions(t, plan.Migrations)
}

func TestDownLatestWithoutDownFails(t *testing.T) {
	m := migrations()
	m[2].DownSQL = ""

	_, err := Down(m, map[string]bool{"001": true, "002": true, "003": true}, "")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDownVersionPathWithMissingDownFails(t *testing.T) {
	m := migrations()
	m[1].DownSQL = ""

	_, err := Down(m, map[string]bool{"001": true, "002": true, "003": true}, "001")
	if err == nil {
		t.Fatal("expected error")
	}
}

func migrations() []loader.Migration {
	return []loader.Migration{
		{Version: "001", Name: "one", UpSQL: "up 1", DownSQL: "down 1"},
		{Version: "002", Name: "two", UpSQL: "up 2", DownSQL: "down 2"},
		{Version: "003", Name: "three", UpSQL: "up 3", DownSQL: "down 3"},
	}
}

func assertVersions(t *testing.T, migrations []loader.Migration, expected ...string) {
	t.Helper()
	if len(migrations) != len(expected) {
		t.Fatalf("expected %d migrations, got %d", len(expected), len(migrations))
	}
	for i := range expected {
		if migrations[i].Version != expected[i] {
			t.Fatalf("expected version[%d] %s, got %s", i, expected[i], migrations[i].Version)
		}
	}
}
