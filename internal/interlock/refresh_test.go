package interlock

import (
	"testing"

	"railx/internal/model"
	"railx/internal/overlap"
	"railx/internal/signal"
	sw "railx/internal/switch"
	"railx/internal/track"
)

// TestRefreshOccupancyKeepsBoundaryOccupied guards the regression where the
// periodic occupancy writeback reverted a freshly occupied boundary section to
// the stale cached state, so CheckSectionClear read it as clear and a route
// could be set over an occupied section.
func TestRefreshOccupancyKeepsBoundaryOccupied(t *testing.T) {
	store := track.NewOccupancyStore()
	trk := track.NewService([]model.SectionID{"T1", "T2"}, store)
	reg := overlap.NewRegistry(nil)
	machine := sw.NewMachine(sw.Config{}, nil)
	signals := signal.NewService(signal.Config{}, nil)
	ic := NewService(Options{Track: trk, Overlaps: reg, Switches: machine, Signals: signals})

	// A train occupies a boundary section straight on the table, after the
	// service's cached snapshot was already captured at construction time.
	if err := trk.Table().SetOccupied("T1", "train-9", 5); err != nil {
		t.Fatal(err)
	}

	// The periodic refresh writes the latest scan back. Before the fix this
	// replayed the stale cache and reverted T1 to clear.
	if err := ic.RefreshOccupancy(); err != nil {
		t.Fatal(err)
	}

	// Route logic must still see the section as occupied after the refresh.
	if err := ic.CheckSectionClear("T1"); err != model.ErrSectionOccupied {
		t.Fatalf("CheckSectionClear(T1) = %v, want ErrSectionOccupied (boundary reverted to clear)", err)
	}
}
