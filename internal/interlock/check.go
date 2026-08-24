package interlock

import "railx/internal/model"

func (s *Service) VerifySwitchesLocked(plan model.RoutePlan) error {
	for _, req := range plan.Switches {
		if err := s.switches.VerifyPosition(req); err != nil {
			return err
		}
		if s.switches.State(req.ID) != model.SwitchLocked {
			return model.ErrSwitchFailed
		}
	}
	return nil
}
