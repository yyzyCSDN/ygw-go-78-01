package interlock

import "testing"

func TestConflictRules(t *testing.T) {
	table := NewConflictTable()
	table.ReplaceAll([]ConflictRule{{RouteA: "R1", RouteB: "R3"}})
	if !table.ConflictsWith("R1", "R3") {
		t.Fatal("R1/R3 must conflict")
	}
	if !table.ConflictsWith("R3", "R1") {
		t.Fatal("conflict must be symmetric")
	}
	if table.ConflictsWith("R1", "R2") {
		t.Fatal("R1/R2 must not conflict")
	}
	table.ReplaceAll(nil)
	if table.ConflictsWith("R1", "R3") {
		t.Fatal("replaced table must not contain the old rule")
	}
}

func TestConflictReplaceAll(t *testing.T) {
	table := NewConflictTable()
	table.ReplaceAll([]ConflictRule{{RouteA: "R1", RouteB: "R2"}})
	table.ReplaceAll([]ConflictRule{{RouteA: "R2", RouteB: "R3"}})
	if table.Count() != 1 {
		t.Fatalf("count = %d, want 1", table.Count())
	}
	if table.ConflictsWith("R1", "R2") {
		t.Fatal("old rule must be replaced")
	}
	if !table.ConflictsWith("R2", "R3") {
		t.Fatal("new rule must apply")
	}
}

func TestConflictSnapshotSorted(t *testing.T) {
	table := NewConflictTable()
	table.ReplaceAll([]ConflictRule{
		{RouteA: "R2", RouteB: "R3"},
		{RouteA: "R1", RouteB: "R2"},
	})
	rules := table.Snapshot()
	if len(rules) != 2 {
		t.Fatalf("snapshot len = %d", len(rules))
	}
	if rules[0].RouteA != "R1" {
		t.Fatalf("first rule = %+v", rules[0])
	}
}
