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

// TestRefreshOccupancyKeepsFreshOccupancy guards the regression where the
// occupancy writeback reverted boundary sections to a stale cached state.
// Occupancy arrives directly on the table (as the scan layer reports it);
// the subsequent refresh must write back the latest scan, not the stale cache,
// so a section that is actually occupied must stay occupied.
func TestRefreshOccupancyKeepsFreshOccupancy(t *testing.T) {
	store := NewOccupancyStore()
	svc := NewService([]model.SectionID{"T1", "T2"}, store)

	// Occupancy for a boundary section arrives straight on the table, after
	// the cached snapshot was already taken.
	if err := svc.Table().SetOccupied("T1", "train-9", 5); err != nil {
		t.Fatal(err)
	}

	// Refresh writes the latest scan back; it must not revert T1 to clear.
	scan := svc.Scan()
	if err := svc.Apply(scan); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Status("T1")
	if err != nil {
		t.Fatalf("Status T1: %v", err)
	}
	if got == nil || got.State != model.SectionOccupied || got.TrainID != "train-9" {
		t.Fatalf("boundary section reverted to stale state: %+v", got)
	}
	// The cached snapshot reported by Snapshot()/Sweep() must match the table
	// after a scan, so route logic never acts on occupancy older than the table.
	if entry, ok := svc.Snapshot().Get("T1"); !ok || entry.State != model.SectionOccupied {
		t.Fatalf("cached snapshot stale for T1: %+v", entry)
	}
}

// TestApplyNilSnapshotIsNoop ensures a nil snapshot is tolerated instead of
// panicking on the empty/cached snapshot path.
func TestApplyNilSnapshotIsNoop(t *testing.T) {
	svc := NewService([]model.SectionID{"T1"}, NewOccupancyStore())
	if err := svc.Apply(nil); err != nil {
		t.Fatalf("Apply(nil) = %v, want nil", err)
	}
}
