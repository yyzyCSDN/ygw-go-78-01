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

type v06BlockConfirm struct {
	block chan struct{}
}

func (b v06BlockConfirm) Confirm(id model.SwitchID, want model.SwitchPosition) error {
	<-b.block
	return nil
}

type v06Ack struct{}

func (v06Ack) ack(id model.SignalID, aspect model.SignalAspect) error {
	return nil
}

func TestRouteSettingTimeoutRecovers(t *testing.T) {
	store := track.NewOccupancyStore()
	trk := track.NewService([]model.SectionID{"T1"}, store)
	reg := overlap.NewRegistry(nil)
	machine := sw.NewMachine(sw.Config{ThrowDelay: time.Millisecond, ConfirmTimeout: time.Second, PollInterval: time.Millisecond}, v06BlockConfirm{block: make(chan struct{})})
	signals := signal.NewService(signal.Config{AckTimeout: time.Second}, v06Ack{}.ack)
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
		SettingTimeout: 40 * time.Millisecond,
	})
	plan := model.RoutePlan{
		ID:       "R1",
		Signal:   "S1",
		Sections: []model.SectionID{"T1"},
		Switches: []model.SwitchRequirement{{ID: "W1", Position: model.SwitchReverse}},
	}
	if err := planner.SetRoute(plan); err == nil {
		t.Fatal("route setting must time out")
	}
	if got := planner.State("R1"); got != model.RouteIdle {
		t.Fatalf("route must return to idle after timeout, got %v", got)
	}
}
