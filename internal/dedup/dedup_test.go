package dedup

import (
	"testing"
)

func TestMarkAndCheck(t *testing.T) {
	table := NewTable()
	if table.AlreadyExecuted("cancel:R1") {
		t.Fatal("new key must not be executed")
	}
	table.MarkExecuted("cancel:R1")
	if !table.AlreadyExecuted("cancel:R1") {
		t.Fatal("marked key must be executed")
	}
	if table.Count() != 1 {
		t.Fatalf("count = %d, want 1", table.Count())
	}
}

func TestHashStable(t *testing.T) {
	if Hash("cancel:R1") != Hash("cancel:R1") {
		t.Fatal("hash must be deterministic")
	}
}

func TestMarkUnique(t *testing.T) {
	table := NewTable()
	table.MarkExecuted("x")
	table.MarkExecuted("y")
	if table.Count() != 2 {
		t.Fatalf("count = %d, want 2", table.Count())
	}
}
