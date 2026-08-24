package sw

import (
	"context"
	"sync"
	"time"

	"railx/internal/model"
)

type Confirmer interface {
	Confirm(id model.SwitchID, want model.SwitchPosition) error
}

type Config struct {
	ThrowDelay     time.Duration
	ConfirmTimeout time.Duration
	PollInterval   time.Duration
}

type Machine struct {
	mu        sync.Mutex
	cfg       Config
	confirmer Confirmer
	positions map[model.SwitchID]model.SwitchPosition
	states    map[model.SwitchID]model.SwitchState
}

func NewMachine(cfg Config, confirmer Confirmer) *Machine {
	return &Machine{
		cfg:       cfg,
		confirmer: confirmer,
		positions: make(map[model.SwitchID]model.SwitchPosition),
		states:    make(map[model.SwitchID]model.SwitchState),
	}
}

func (m *Machine) Position(id model.SwitchID) model.SwitchPosition {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.positions[id]
}

func (m *Machine) State(id model.SwitchID) model.SwitchState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.states[id]
}

func (m *Machine) set(id model.SwitchID, pos model.SwitchPosition, st model.SwitchState) {
	m.positions[id] = pos
	m.states[id] = st
}

func (m *Machine) Throw(id model.SwitchID, want model.SwitchPosition) error {
	m.mu.Lock()
	if m.positions[id] == want {
		if m.states[id] != model.SwitchReverseHeld {
			if !model.CanTransitionSwitch(m.states[id], model.SwitchReverseHeld) {
				m.mu.Unlock()
				return model.ErrSwitchMoving
			}
			m.states[id] = model.SwitchReverseHeld
		}
		m.mu.Unlock()
		return nil
	}
	if !model.CanTransitionSwitch(m.states[id], model.SwitchMoving) {
		m.mu.Unlock()
		return model.ErrSwitchMoving
	}
	m.states[id] = model.SwitchMoving
	m.mu.Unlock()
	if m.cfg.ThrowDelay > 0 {
		time.Sleep(m.cfg.ThrowDelay)
	}
	return nil
}

func (m *Machine) Confirm(id model.SwitchID, want model.SwitchPosition) error {
	if m.confirmer != nil {
		if err := m.confirmer.Confirm(id, want); err != nil {
			m.recordFailure(id)
			return err
		}
	}
	m.mu.Lock()
	if m.states[id] != model.SwitchReverseHeld {
		if !model.CanTransitionSwitch(m.states[id], model.SwitchReverseHeld) {
			m.mu.Unlock()
			return model.ErrSwitchFailed
		}
		m.set(id, want, model.SwitchReverseHeld)
	}
	m.mu.Unlock()
	return nil
}

func (m *Machine) recordFailure(id model.SwitchID) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.states[id] = model.SwitchIdle
}

// Reset forces a switch back to Idle. It is the fail-safe used when a route
// setting attempt aborts (for example on setting timeout): unlike Unlock it
// transitions out of SwitchMoving as well, so a switch stuck mid-throw does
// not keep the throat blocked.
func (m *Machine) Reset(id model.SwitchID) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.states[id] = model.SwitchIdle
}

func (m *Machine) throwWithFailSafe(req model.SwitchRequirement) error {
	if m.states[req.ID] == model.SwitchMoving {
		return model.ErrSwitchMoving
	}
	if err := m.Throw(req.ID, req.Position); err != nil {
		m.recordFailure(req.ID)
		return err
	}
	return nil
}

func (m *Machine) confirmWithFailSafe(req model.SwitchRequirement) error {
	if err := m.Confirm(req.ID, req.Position); err != nil {
		m.recordFailure(req.ID)
		return err
	}
	if err := m.VerifyPosition(req); err != nil {
		m.recordFailure(req.ID)
		return err
	}
	return nil
}

func (m *Machine) Lock(id model.SwitchID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !model.CanTransitionSwitch(m.states[id], model.SwitchLocked) {
		return model.ErrSwitchMoving
	}
	m.states[id] = model.SwitchLocked
	return nil
}

func (m *Machine) Unlock(id model.SwitchID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !model.CanTransitionSwitch(m.states[id], model.SwitchIdle) {
		return model.ErrSwitchMoving
	}
	m.states[id] = model.SwitchIdle
	return nil
}

func (m *Machine) VerifyPosition(req model.SwitchRequirement) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.positions[req.ID] != req.Position {
		return model.ErrSwitchFailed
	}
	return nil
}

func (m *Machine) WaitPosition(ctx context.Context, req model.SwitchRequirement) error {
	poll := m.cfg.PollInterval
	if poll <= 0 {
		poll = 5 * time.Millisecond
	}
	ticker := time.NewTicker(poll)
	defer ticker.Stop()
	for {
		m.mu.Lock()
		pos := m.positions[req.ID]
		m.mu.Unlock()
		if pos == req.Position {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
func (m *Machine) ThrowAndConfirm(req model.SwitchRequirement) error {
	if err := m.throwWithFailSafe(req); err != nil {
		return err
	}
	if err := m.confirmWithFailSafe(req); err != nil {
		return err
	}
	return nil
}
