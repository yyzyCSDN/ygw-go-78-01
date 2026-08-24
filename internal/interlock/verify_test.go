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

type v01Confirmer struct{}

func (v01Confirmer) Confirm(id model.SwitchID, want model.SwitchPosition) error {
	return nil
}

type v01Ack struct{}

func (v01Ack) ack(id model.SignalID, aspect model.SignalAspect) error {
	return nil
}

func TestOverlapLockedOnRouteSetting(t *testing.T) {
	store := track.NewOccupancyStore()
	trk := track.NewService([]model.SectionID{"T1", "T2", "T6"}, store)
	reg := overlap.NewRegistry([]overlap.Definition{{ID: "OV1", Sections: []model.SectionID{"T6"}}})
	machine := sw.NewMachine(sw.Config{ThrowDelay: time.Millisecond, ConfirmTimeout: time.Second, PollInterval: time.Millisecond}, v01Confirmer{})
	signals := signal.NewService(signal.Config{AckTimeout: time.Second}, v01Ack{}.ack)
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
		Overlap:  "OV1",
		Sections: []model.SectionID{"T1", "T2"},
		Switches: []model.SwitchRequirement{{ID: "W1", Position: model.SwitchNormal}},
	}
	if err := planner.SetRoute(plan); err != nil {
		t.Fatal(err)
	}
	if !reg.IsLocked("OV1") {
		t.Fatal("overlap must be locked after route setting")
	}
	if reg.Holder("OV1") != "R1" {
		t.Fatalf("overlap holder = %s, want R1", reg.Holder("OV1"))
	}
}
