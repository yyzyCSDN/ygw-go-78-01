package track

import (
	"testing"

	"railx/internal/model"
)

func TestTableRegisterStatus(t *testing.T) {
	table := NewTable()
	table.Register([]model.SectionID{"T1", "T2"})
	if table.Len() != 2 {
		t.Fatalf("len = %d, want 2", table.Len())
	}
	rec, ok := table.Status("T1")
	if !ok {
		t.Fatal("T1 must exist")
	}
	if rec.State != model.SectionClear {
		t.Fatalf("T1 state = %v, want clear", rec.State)
	}
	table.Register([]model.SectionID{"T1"})
	if table.Len() != 2 {
		t.Fatalf("duplicate register changed len = %d", table.Len())
	}
}

func TestTableOccupyClear(t *testing.T) {
	table := NewTable()
	table.Register([]model.SectionID{"T1"})
	if err := table.SetOccupied("T1", "train-1", 10); err != nil {
		t.Fatal(err)
	}
	rec, _ := table.Status("T1")
	if rec.State != model.SectionOccupied || rec.TrainID != "train-1" {
		t.Fatalf("occupy not applied: %+v", rec)
	}
	if err := table.SetClear("T1", 11); err != nil {
		t.Fatal(err)
	}
	rec, _ = table.Status("T1")
	if rec.State != model.SectionClear || rec.TrainID != "" {
		t.Fatalf("clear not applied: %+v", rec)
	}
}

func TestTableUnknownSection(t *testing.T) {
	table := NewTable()
	if err := table.SetOccupied("T9", "train-1", 1); err == nil {
		t.Fatal("unknown section must error")
	}
	if _, ok := table.Status("T9"); ok {
		t.Fatal("unknown section must not exist")
	}
}

func TestSnapshotEquals(t *testing.T) {
	table := NewTable()
	table.Register([]model.SectionID{"T1"})
	snap := SnapshotFromTable(table, 1)
	if !snap.Equals(SnapshotFromTable(table, 2)) {
		t.Fatal("equal snapshots must compare equal")
	}
	table.SetOccupied("T1", "train-1", 1)
	if snap.Equals(SnapshotFromTable(table, 2)) {
		t.Fatal("different snapshots must not compare equal")
	}
}
