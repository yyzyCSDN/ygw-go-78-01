package signal

import (
	"railx/internal/model"
)

type SwitchClient interface {
	ThrowAndConfirm(req model.SwitchRequirement) error
	VerifyPosition(req model.SwitchRequirement) error
}

func AspectForState(state model.RouteState, approach bool) model.SignalAspect {
	if state == model.RouteLocked {
		if approach {
			return model.AspectProceed
		}
		return model.AspectProceed
	}
	return model.AspectStop
}
