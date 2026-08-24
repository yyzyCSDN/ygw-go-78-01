package sw

import (
	"context"
	"errors"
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

func TestWaitPositionHonoursContext(t *testing.T) {
	machine := NewMachine(Config{ThrowDelay: time.Millisecond, ConfirmTimeout: time.Second, PollInterval: time.Millisecond}, okConfirmer{})
	// W1 is left in Normal; we ask it to wait for Reverse without ever
	// throwing, so the position never matches.
	req := model.SwitchRequirement{ID: "W1", Position: model.SwitchReverse}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err := machine.WaitPosition(ctx, req)
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want DeadlineExceeded", err)
	}
}

func TestResetClearsMoving(t *testing.T) {
	machine := NewMachine(Config{ThrowDelay: time.Millisecond, ConfirmTimeout: time.Second, PollInterval: time.Millisecond}, okConfirmer{})
	req := model.SwitchRequirement{ID: "W1", Position: model.SwitchReverse}
	if err := machine.ThrowAndConfirm(req); err != nil {
		t.Fatal(err)
	}
	if machine.State("W1") != model.SwitchReverseHeld {
		t.Fatalf("state = %v, want reverse held", machine.State("W1"))
	}
	machine.Reset("W1")
	if machine.State("W1") != model.SwitchIdle {
		t.Fatalf("after reset state = %v, want idle", machine.State("W1"))
	}
}
