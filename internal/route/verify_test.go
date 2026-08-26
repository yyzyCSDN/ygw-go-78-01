package route_test

import (
	"testing"
	"time"

	"railx/internal/dedup"
	"railx/internal/interlock"
	"railx/internal/model"
	"railx/internal/overlap"
	"railx/internal/record"
	"railx/internal/route"
	"railx/internal/signal"
	sw "railx/internal/switch"
	"railx/internal/track"
)

type v08Confirmer struct{}

func (v08Confirmer) Confirm(id model.SwitchID, want model.SwitchPosition) error {
	return nil
}

type v08Ack struct{}

func (v08Ack) ack(id model.SignalID, aspect model.SignalAspect) error {
	return nil
}

func TestRouteRecoveryUsesLatestSnapshot(t *testing.T) {
	store := track.NewOccupancyStore()
	trk := track.NewService([]model.SectionID{"T1"}, store)
	reg := overlap.NewRegistry(nil)
	machine := sw.NewMachine(sw.Config{ThrowDelay: time.Millisecond, ConfirmTimeout: time.Second, PollInterval: time.Millisecond}, v08Confirmer{})
	signals := signal.NewService(signal.Config{AckTimeout: time.Second}, v08Ack{}.ack)
	signals.Register("S1")
	ic := interlock.NewService(interlock.Options{Track: trk, Overlaps: reg, Switches: machine, Signals: signals})
	journal := record.NewJournal(t.TempDir())
	t.Cleanup(func() { _ = journal.Close() })
	planner := route.NewPlanner(route.Options{
		Interlock:      ic,
		Switches:       machine,
		Journal:        journal,
		Dedup:          dedup.NewTable(),
		CancelSink:     store,
		SettingTimeout: time.Second,
	})
	plan := model.RoutePlan{
		ID:       "R1",
		Signal:   "S1",
		Sections: []model.SectionID{"T1"},
		Switches: []model.SwitchRequirement{{ID: "W1", Position: model.SwitchReverse}},
	}
	if err := planner.SetRoute(plan); err != nil {
		t.Fatal(err)
	}
	if err := planner.Unlock("R1"); err != nil {
		t.Fatal(err)
	}
	if err := trk.Table().SetOccupied("T1", "train-9", 2); err != nil {
		t.Fatal(err)
	}
	trk.CaptureBoot()
	if err := trk.Rebase([]track.Entry{{Section: "T1", State: model.SectionClear, Seq: 3}}); err != nil {
		t.Fatal(err)
	}
	if err := planner.Rebuild(trk); err != nil {
		t.Fatal(err)
	}
	if got := planner.State("R1"); got != model.RouteIdle {
		t.Fatalf("already-unlocked route must stay idle, got %v", got)
	}
	if got := machine.State("W1"); got != model.SwitchIdle {
		t.Fatalf("switch must stay idle during recovery, got %v", got)
	}
}
