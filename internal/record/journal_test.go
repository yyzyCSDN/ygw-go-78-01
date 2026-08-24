package record

import (
	"testing"

	"railx/internal/model"
)

func TestWriteAndRead(t *testing.T) {
	dir := t.TempDir()
	journal := NewJournal(dir)
	for i := 0; i < 3; i++ {
		if err := journal.WriteEvent("route_set", model.RouteID("R1"), "up", uint64(i)); err != nil {
			t.Fatal(err)
		}
	}
	if journal.Seq() != 3 {
		t.Fatalf("seq = %d, want 3", journal.Seq())
	}
	events, err := journal.ReadLast(-1)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 {
		t.Fatalf("events = %d, want 3", len(events))
	}
	if events[0].Kind != "route_set" || events[0].Route != "R1" {
		t.Fatalf("event = %+v", events[0])
	}
	if err := journal.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestReadLastLimit(t *testing.T) {
	dir := t.TempDir()
	journal := NewJournal(dir)
	for i := 0; i < 5; i++ {
		if err := journal.WriteEvent("route_set", model.RouteID("R1"), "x", uint64(i)); err != nil {
			t.Fatal(err)
		}
	}
	events, err := journal.ReadLast(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("events = %d, want 2", len(events))
	}
}

func TestRotate(t *testing.T) {
	dir := t.TempDir()
	journal := NewJournal(dir)
	if err := journal.WriteEvent("route_set", "R1", "x", 1); err != nil {
		t.Fatal(err)
	}
	if err := journal.Rotate(); err != nil {
		t.Fatal(err)
	}
	if err := journal.WriteEvent("route_set", "R2", "y", 2); err != nil {
		t.Fatal(err)
	}
	count, err := journal.Count()
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("count = %d, want 1 after rotate", count)
	}
}
