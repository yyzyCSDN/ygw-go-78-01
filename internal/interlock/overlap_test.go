package interlock

import (
	"testing"
	"time"

	"railx/internal/model"
	"railx/internal/overlap"
	"railx/internal/signal"
	sw "railx/internal/switch"
	"railx/internal/track"
)

type okConfirmer struct{}

func (okConfirmer) Confirm(id model.SwitchID, want model.SwitchPosition) error { return nil }

type okAck struct{}

func (okAck) Ack(id model.SignalID, aspect model.SignalAspect) error { return nil }

// newTestService wires an interlock.Service whose overlap registry holds a real
// protection section (OV1 -> T6), as the mainline does in production.
func newTestService(t *testing.T) *Service {
	t.Helper()
	store := track.NewOccupancyStore()
	trk := track.NewService([]model.SectionID{"T1", "T2", "T3", "T6"}, store)
	reg := overlap.NewRegistry([]overlap.Definition{{ID: "OV1", Sections: []model.SectionID{"T6"}}})
	machine := sw.NewMachine(sw.Config{
		ThrowDelay:     time.Millisecond,
		ConfirmTimeout: time.Second,
		PollInterval:   time.Millisecond,
	}, okConfirmer{})
	signals := signal.NewService(signal.Config{AckTimeout: time.Second}, okAck{}.Ack)
	signals.Register("S1")
	signals.Register("S2")
	return NewService(Options{Track: trk, Overlaps: reg, Switches: machine, Signals: signals})
}

// TestOverlapLockBlocksNeighbour reproduces the near-miss: a mainline route
// holds OV1 as its protection section, and a neighbouring route sharing the
// same overlap must be refused. Before the fix, Lock never persisted the lock
// state, so CheckOverlapFree returned nil and the neighbour would open.
func TestOverlapLockBlocksNeighbour(t *testing.T) {
	svc := newTestService(t)

	// Mainline through route R1 locks its protection overlap OV1.
	main := model.RoutePlan{
		ID:       "R1",
		Signal:   "S1",
		Overlap:  "OV1",
		Sections: []model.SectionID{"T1", "T2"},
		Switches: []model.SwitchRequirement{{ID: "W1", Position: model.SwitchNormal}},
	}
	if err := svc.LockRouteResources(main); err != nil {
		t.Fatalf("lock mainline: %v", err)
	}
	if !svc.overlaps.IsLocked("OV1") {
		t.Fatal("protection overlap must be locked when mainline route is set")
	}

	// A neighbouring route that needs the same protection section must be
	// refused: the overlap-free check must now see the persisted lock.
	neighbour := model.RoutePlan{
		ID:       "R2",
		Signal:   "S2",
		Overlap:  "OV1",
		Sections: []model.SectionID{"T3"},
		Switches: []model.SwitchRequirement{{ID: "W2", Position: model.SwitchNormal}},
	}
	if err := svc.CheckOverlapFree("OV1"); err == nil {
		t.Fatal("overlap must read as busy once the mainline has locked it")
	}
	if err := svc.LockRouteResources(neighbour); err == nil {
		t.Fatal("neighbouring route sharing the overlap must be refused")
	}

	// Releasing the mainline frees the overlap and the neighbour may proceed.
	if err := svc.ReleaseRouteResources(main); err != nil {
		t.Fatal(err)
	}
	if svc.overlaps.IsLocked("OV1") {
		t.Fatal("overlap must be released with the mainline route")
	}
	if err := svc.CheckOverlapFree("OV1"); err != nil {
		t.Fatalf("overlap must be free after release: %v", err)
	}
}
