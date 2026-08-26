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
	waitCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		var first error
		for _, req := range plan.Switches {
			if err := p.switches.ThrowAndConfirm(req); err != nil {
				first = err
				break
			}
			if err := p.switches.WaitPosition(waitCtx, req); err != nil {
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
	case <-time.After(timeout):
		cancel()
		return model.ErrSettingTimeout
	}
}
