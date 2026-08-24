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

type upgradeAck struct{}

func (upgradeAck) Ack(id model.SignalID, aspect model.SignalAspect) error { return nil }

// buildService constructs an interlock.Service wired to minimal collaborators,
// enough to exercise the signal-upgrade / conflict-refresh path.
func buildService(t *testing.T) *Service {
	t.Helper()
	store := track.NewOccupancyStore()
	trk := track.NewService([]model.SectionID{"T1", "T2"}, store)
	reg := overlap.NewRegistry(nil)
	machine := sw.NewMachine(sw.Config{
		ThrowDelay:     time.Millisecond,
		ConfirmTimeout: time.Second,
		PollInterval:   time.Millisecond,
	}, nil)
	signals := signal.NewService(signal.Config{AckTimeout: time.Second}, upgradeAck{}.Ack)
	signals.Register("S1")
	return NewService(Options{Track: trk, Overlaps: reg, Switches: machine, Signals: signals})
}

// TestUpgradeSignalRefreshesConflicts verifies the bug fix: after a signal is
// upgraded, the supplied conflict rules must replace the stale table so that
// routes which became mutually hostile after the rebuild are rejected.
func TestUpgradeSignalRefreshesConflicts(t *testing.T) {
	svc := buildService(t)
	svc.ConflictTable().ReplaceAll([]ConflictRule{
		{RouteA: "R1", RouteB: "R3"},
	})

	// Simulate the rebuild: S1 changes and the old R1/R3 hostility no longer
	// applies; instead R1 now conflicts with R2.
	if err := svc.UpgradeSignal("S1", model.AspectProceed, []ConflictRule{
		{RouteA: "R1", RouteB: "R2"},
	}); err != nil {
		t.Fatal(err)
	}

	if svc.ConflictTable().ConflictsWith("R1", "R3") {
		t.Fatal("stale R1/R3 conflict must be cleared after upgrade")
	}
	if !svc.ConflictTable().ConflictsWith("R1", "R2") {
		t.Fatal("new R1/R2 conflict must be installed after upgrade")
	}
}

// TestUpgradeSignalInvokesOnUpgrade verifies the bug fix: the upgrade hook must
// fire so downstream caches (e.g. the planner's allowed-route cache) are
// invalidated; otherwise decisions taken before the rebuild stay cached.
func TestUpgradeSignalInvokesOnUpgrade(t *testing.T) {
	svc := buildService(t)
	fired := false
	svc.SetOnUpgrade(func() { fired = true })

	if err := svc.UpgradeSignal("S1", model.AspectProceed, nil); err != nil {
		t.Fatal(err)
	}
	if !fired {
		t.Fatal("onUpgrade must fire so cached allow-decisions are invalidated")
	}
}

// TestUpgradeSignalFailureLeavesConflictsUntouched verifies that a signal-ack
// failure aborts before mutating the conflict table, so a failed upgrade does
// not leave the interlocking half-rebuilt.
func TestUpgradeSignalFailureLeavesConflictsUntouched(t *testing.T) {
	svc := buildService(t)
	svc.ConflictTable().ReplaceAll([]ConflictRule{
		{RouteA: "R1", RouteB: "R3"},
	})

	failing := signal.NewService(signal.Config{AckTimeout: time.Second},
		func(model.SignalID, model.SignalAspect) error { return model.ErrSignalFailed })
	failing.Register("S1")
	svc.signals = failing

	err := svc.UpgradeSignal("S1", model.AspectProceed, []ConflictRule{
		{RouteA: "R1", RouteB: "R2"},
	})
	if err == nil {
		t.Fatal("upgrade with a failing ack must error")
	}
	if !svc.ConflictTable().ConflictsWith("R1", "R3") {
		t.Fatal("conflict table must be untouched when the signal ack fails")
	}
	if svc.ConflictTable().ConflictsWith("R1", "R2") {
		t.Fatal("new rules must not be installed when the signal ack fails")
	}
}
