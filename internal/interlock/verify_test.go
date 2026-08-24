package interlock_test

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

type v05Confirmer struct{}

func (v05Confirmer) Confirm(id model.SwitchID, want model.SwitchPosition) error {
	return nil
}

type v05Ack struct{}

func (v05Ack) ack(id model.SignalID, aspect model.SignalAspect) error {
	return nil
}

func TestConflictTableRefreshedOnSignalUpgrade(t *testing.T) {
	store := track.NewOccupancyStore()
	trk := track.NewService([]model.SectionID{"T1", "T2", "T3"}, store)
	reg := overlap.NewRegistry(nil)
	machine := sw.NewMachine(sw.Config{ThrowDelay: time.Millisecond, ConfirmTimeout: time.Second, PollInterval: time.Millisecond}, v05Confirmer{})
	signals := signal.NewService(signal.Config{AckTimeout: time.Second}, v05Ack{}.ack)
	signals.Register("S1")
	signals.Register("S2")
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
	planA := model.RoutePlan{
		ID:       "R1",
		Signal:   "S1",
		Sections: []model.SectionID{"T1", "T2"},
		Switches: []model.SwitchRequirement{{ID: "W1", Position: model.SwitchNormal}},
	}
	planB := model.RoutePlan{
		ID:       "R2",
		Signal:   "S2",
		Sections: []model.SectionID{"T2", "T3"},
		Switches: []model.SwitchRequirement{{ID: "W1", Position: model.SwitchNormal}},
	}
	if err := planner.CanSet(planB); err != nil {
		t.Fatal("R2 must be settable before upgrade")
	}
	if err := planner.SetRoute(planA); err != nil {
		t.Fatal(err)
	}
	rules := []interlock.ConflictRule{{RouteA: "R1", RouteB: "R2"}}
	if err := ic.UpgradeSignal("S2", model.AspectStop, rules); err != nil {
		t.Fatal(err)
	}
	if err := planner.CanSet(planB); err == nil {
		t.Fatal("R2 must conflict with active R1 after upgrade")
	}
}
