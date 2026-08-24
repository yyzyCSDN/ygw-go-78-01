package main

import "railx/internal/model"

func (a *Application) LoadYard() error {
	a.interlock.ConflictTable().ReplaceAll(initialConflictRules())
	boot := a.track.Boot()
	if len(boot.Entries) != a.track.SectionCount() {
		return model.ErrUnknownSection
	}
	for _, yp := range yardPlans() {
		for _, req := range yp.Switches {
			if a.switches.State(req.ID) == model.SwitchMoving {
				return model.ErrSwitchMoving
			}
		}
		for _, sec := range yp.Sections {
			if _, err := a.track.Status(sec); err != nil {
				return err
			}
		}
	}
	a.track.CaptureBoot()
	return nil
}
