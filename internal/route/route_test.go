package route

import (
	"testing"
	"time"

	"railx/internal/dedup"
	"railx/internal/interlock"
	"railx/internal/model"
	"railx/internal/overlap"
	"railx/internal/record"
	"railx/internal/signal"
	sw "railx/internal/switch"
	"railx/internal/track"
)

type routeConfirmer struct{}

func (routeConfirmer) Confirm(id model.SwitchID, want model.SwitchPosition) error {
	return nil
}

type routeAck struct{}

func (routeAck) ack(id model.SignalID, aspect model.SignalAspect) error {
	return nil
}

func buildPlanner(t *testing.T, dir string) (*Planner, *track.Service, *sw.Machine, *signal.Service) {
	t.Helper()
	store := track.NewOccupancyStore()
	trk := track.NewService([]model.SectionID{"T1", "T2"}, store)
	reg := overlap.NewRegistry(nil)
	machine := sw.NewMachine(sw.Config{ThrowDelay: time.Millisecond, ConfirmTimeout: time.Second, PollInterval: time.Millisecond}, routeConfirmer{})
	signals := signal.NewService(signal.Config{AckTimeout: time.Second}, routeAck{}.ack)
	signals.Register("S1")
	ic := interlock.NewService(interlock.Options{Track: trk, Overlaps: reg, Switches: machine, Signals: signals})
	journal := record.NewJournal(dir)
	t.Cleanup(func() { _ = journal.Close() })
	dedupTable := dedup.NewTable()
	planner := NewPlanner(Options{
		Interlock:      ic,
		Switches:       machine,
		Journal:        journal,
		Dedup:          dedupTable,
		CancelSink:     store,
		SettingTimeout: time.Second,
	})
	return planner, trk, machine, signals
}

func TestSetAndUnlockRoute(t *testing.T) {
	planner, _, machine, signals := buildPlanner(t, t.TempDir())
	plan := model.RoutePlan{
		ID:       "R1",
		Signal:   "S1",
		Sections: []model.SectionID{"T1", "T2"},
		Switches: []model.SwitchRequirement{{ID: "W1", Position: model.SwitchNormal}},
	}
	if err := planner.SetRoute(plan); err != nil {
		t.Fatal(err)
	}
	if planner.State("R1") != model.RouteLocked {
		t.Fatalf("state = %v, want locked", planner.State("R1"))
	}
	if machine.State("W1") != model.SwitchLocked {
		t.Fatalf("switch state = %v, want locked", machine.State("W1"))
	}
	if signals.Aspect("S1") != model.AspectProceed {
		t.Fatalf("signal = %v, want proceed", signals.Aspect("S1"))
	}
	if err := planner.Unlock("R1"); err != nil {
		t.Fatal(err)
	}
	if planner.State("R1") != model.RouteIdle {
		t.Fatalf("state = %v, want idle", planner.State("R1"))
	}
}

func TestCancelRouteHappyPath(t *testing.T) {
	planner, _, _, _ := buildPlanner(t, t.TempDir())
	plan := model.RoutePlan{
		ID:       "R2",
		Signal:   "S1",
		Sections: []model.SectionID{"T1"},
		Switches: []model.SwitchRequirement{{ID: "W2", Position: model.SwitchReverse}},
	}
	if err := planner.SetRoute(plan); err != nil {
		t.Fatal(err)
	}
	if err := planner.Cancel("R2"); err != nil {
		t.Fatal(err)
	}
	if planner.State("R2") != model.RouteIdle {
		t.Fatalf("state = %v, want idle", planner.State("R2"))
	}
	if err := planner.Cancel("R2"); err == nil {
		t.Fatal("cancelling an idle route must error")
	}
}
