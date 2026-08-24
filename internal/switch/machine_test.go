package sw

import (
	"testing"
	"time"

	"railx/internal/model"
)

type okConfirmer struct{}

func (okConfirmer) Confirm(id model.SwitchID, want model.SwitchPosition) error {
	return nil
}

func TestThrowSuccess(t *testing.T) {
	machine := NewMachine(Config{ThrowDelay: time.Millisecond, ConfirmTimeout: time.Second, PollInterval: time.Millisecond}, okConfirmer{})
	req := model.SwitchRequirement{ID: "W1", Position: model.SwitchReverse}
	if err := machine.ThrowAndConfirm(req); err != nil {
		t.Fatal(err)
	}
	if machine.Position("W1") != model.SwitchReverse {
		t.Fatalf("position = %v, want reverse", machine.Position("W1"))
	}
	if machine.State("W1") != model.SwitchReverseHeld {
		t.Fatalf("state = %v, want reverse held", machine.State("W1"))
	}
}

func TestThrowAlreadyInPosition(t *testing.T) {
	machine := NewMachine(Config{ThrowDelay: time.Millisecond, ConfirmTimeout: time.Second, PollInterval: time.Millisecond}, okConfirmer{})
	req := model.SwitchRequirement{ID: "W1", Position: model.SwitchNormal}
	if err := machine.ThrowAndConfirm(req); err != nil {
		t.Fatal(err)
	}
	if err := machine.VerifyPosition(req); err != nil {
		t.Fatal(err)
	}
}

func TestLockUnlock(t *testing.T) {
	machine := NewMachine(Config{ThrowDelay: time.Millisecond, ConfirmTimeout: time.Second, PollInterval: time.Millisecond}, okConfirmer{})
	req := model.SwitchRequirement{ID: "W1", Position: model.SwitchReverse}
	_ = machine.ThrowAndConfirm(req)
	if err := machine.Lock("W1"); err != nil {
		t.Fatal(err)
	}
	if machine.State("W1") != model.SwitchLocked {
		t.Fatalf("state = %v, want locked", machine.State("W1"))
	}
	if err := machine.Unlock("W1"); err != nil {
		t.Fatal(err)
	}
	if machine.State("W1") != model.SwitchIdle {
		t.Fatalf("state = %v, want idle", machine.State("W1"))
	}
}
