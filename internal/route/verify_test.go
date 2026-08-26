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

type v10Confirmer struct{}

func (v10Confirmer) Confirm(id model.SwitchID, want model.SwitchPosition) error {
	return nil
}

type v10Ack struct{}

func (v10Ack) ack(id model.SignalID, aspect model.SignalAspect) error {
	return nil
}

func TestCancelWritebackErrorNotSwallowed(t *testing.T) {
	store := track.NewOccupancyStore()
	trk := track.NewService([]model.SectionID{"T1"}, store)
	reg := overlap.NewRegistry(nil)
	machine := sw.NewMachine(sw.Config{ThrowDelay: time.Millisecond, ConfirmTimeout: time.Second, PollInterval: time.Millisecond}, v10Confirmer{})
	signals := signal.NewService(signal.Config{AckTimeout: time.Second}, v10Ack{}.ack)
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
		ID:       "R3",
		Signal:   "S1",
		Sections: []model.SectionID{"T1"},
		Switches: []model.SwitchRequirement{{ID: "W2", Position: model.SwitchReverse}},
	}
	if err := planner.SetRoute(plan); err != nil {
		t.Fatal(err)
	}
	store.Close()
	if err := planner.Cancel("R3"); err == nil {
		t.Fatal("cancel must surface writeback failure")
	}
	if got := planner.State("R3"); got != model.RouteLocked {
		t.Fatalf("route must stay locked after failed writeback, got %v", got)
	}
	store.Open()
	if err := planner.Cancel("R3"); err != nil {
		t.Fatalf("retry after recovery must succeed: %v", err)
	}
	if got := planner.State("R3"); got != model.RouteIdle {
		t.Fatalf("route must be idle after successful cancel, got %v", got)
	}
}
