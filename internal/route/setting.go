package route

import (
	"context"
	"time"

	"railx/internal/model"
)

func (p *Planner) settingFlow(plan model.RoutePlan) error {
	timeout := p.settingTimeout
	if timeout <= 0 {
		timeout = 8 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		var first error
		for _, req := range plan.Switches {
			if err := p.switches.ThrowAndConfirm(req); err != nil {
				first = err
				break
			}
			if err := p.switches.WaitPosition(ctx, req); err != nil {
				first = err
				break
			}
		}
		done <- first
	}()
	select {
	case err := <-done:
		if err != nil {
			return err
		}
		for _, req := range plan.Switches {
			_ = p.switches.Lock(req.ID)
		}
		return nil
	case <-ctx.Done():
		// The setting timeout fired. ctx now cancels the setting goroutine:
		// WaitPosition honours ctx and unwinds promptly. We still wait for
		// the goroutine to finish so it is no longer touching switch state
		// before SetRoute rolls the route back, but only up to a short grace
		// period so a hardware Throw/Confirm that blocks outside our context
		// cannot hang route setting forever.
		select {
		case <-done:
		case <-time.After(settingUnwindGrace):
		}
		return model.ErrSettingTimeout
	}
}

// settingUnwindGrace is the maximum time settingFlow waits for its setting
// goroutine to unwind after the setting timeout fires. WaitPosition returns
// within one poll interval of ctx being cancelled; this grace only matters if
// the goroutine is blocked inside an opaque hardware Throw/Confirm call.
const settingUnwindGrace = 500 * time.Millisecond

// rollbackSetting reverses the partial work of a failed SetRoute: it releases
// the interlock resources that were locked up front, drops the route from the
// active set if it had been promoted, forces any switch left mid-throw back to
// Idle, and finally returns the route to RouteIdle so it can be set again. It
// is best-effort and never masks the original setting error.
func (p *Planner) rollbackSetting(plan model.RoutePlan) {
	for _, req := range plan.Switches {
		p.switches.Reset(req.ID)
	}
	if p.interlock != nil {
		p.interlock.DropActive(plan.ID)
		_ = p.interlock.ReleaseRouteResources(plan)
	}
	_ = p.setState(plan.ID, model.RouteIdle)
}
