package route

import (
	"errors"
	"sync"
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

// TestSettingTimeoutRollsBackToIdle reproduces the throat-block bug: when the
// setting timeout fired, the setting goroutine used to keep waiting forever
// (context.Background, no cancellation) and the route stayed in RouteSetting,
// so every later conflicting route queued up. After the fix the route must
// return to Idle, switches must not be left mid-throw, and the route must be
// settable again.
func TestSettingTimeoutRollsBackToIdle(t *testing.T) {
	// A confirmer that can be parked inside Confirm (simulating hardware that
	// never reports the switch in position) and later released so the setting
	// goroutine unwinds. While parked, Confirm blocks the setting goroutine so
	// the setting timeout is guaranteed to fire.
	conf := newToggleConfirmer()

	store := track.NewOccupancyStore()
	trk := track.NewService([]model.SectionID{"T1", "T2"}, store)
	reg := overlap.NewRegistry(nil)
	machine := sw.NewMachine(sw.Config{ThrowDelay: time.Millisecond, ConfirmTimeout: time.Second, PollInterval: time.Millisecond}, conf)
	signals := signal.NewService(signal.Config{AckTimeout: time.Second}, routeAck{}.ack)
	signals.Register("S1")
	ic := interlock.NewService(interlock.Options{Track: trk, Overlaps: reg, Switches: machine, Signals: signals})
	journal := record.NewJournal(t.TempDir())
	t.Cleanup(func() { _ = journal.Close() })
	planner := NewPlanner(Options{
		Interlock:      ic,
		Switches:       machine,
		Journal:        journal,
		Dedup:          dedup.NewTable(),
		CancelSink:     store,
		SettingTimeout: 40 * time.Millisecond,
	})
	plan := model.RoutePlan{
		ID:       "RT",
		Signal:   "S1",
		Sections: []model.SectionID{"T1", "T2"},
		Switches: []model.SwitchRequirement{{ID: "W1", Position: model.SwitchReverse}},
	}

	err := planner.SetRoute(plan)
	if !errors.Is(err, model.ErrSettingTimeout) {
		t.Fatalf("err = %v, want ErrSettingTimeout", err)
	}
	if planner.State("RT") != model.RouteIdle {
		t.Fatalf("route state = %v, want idle (must roll back after timeout)", planner.State("RT"))
	}
	if machine.State("W1") != model.SwitchIdle {
		t.Fatalf("switch state = %v, want idle (must reset after timeout, not left mid-throw)", machine.State("W1"))
	}

	// Release the parked setting goroutine so it unwinds (no leak), then make
	// the confirmer succeed so the route can actually be set on retry.
	conf.release()
	conf.succeed()
	time.Sleep(20 * time.Millisecond) // let the parked goroutine observe and exit

	// The route must be settable again without restarting the process.
	if err := planner.SetRoute(plan); err != nil {
		t.Fatalf("re-setting route after timeout rollback: %v", err)
	}
	if planner.State("RT") != model.RouteLocked {
		t.Fatalf("route state = %v, want locked after re-set", planner.State("RT"))
	}
}

type toggleConfirmer struct {
	mu       sync.Mutex
	block    bool
	wakeup   chan struct{}
	released bool
}

func newToggleConfirmer() *toggleConfirmer {
	return &toggleConfirmer{block: true, wakeup: make(chan struct{})}
}

func (t *toggleConfirmer) Confirm(id model.SwitchID, want model.SwitchPosition) error {
	t.mu.Lock()
	block := t.block
	t.mu.Unlock()
	if block {
		<-t.wakeup
		return model.ErrSwitchFailed // the timed-out throw is treated as failed
	}
	return nil
}

func (t *toggleConfirmer) release() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.released {
		t.released = true
		close(t.wakeup)
	}
}

func (t *toggleConfirmer) succeed() {
	t.mu.Lock()
	t.block = false
	t.mu.Unlock()
}
