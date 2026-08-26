package route

import (
	"railx/internal/model"
)

func (p *Planner) Cancel(id model.RouteID) error {
	rec, ok := p.state.Get(id)
	if !ok {
		return model.ErrRouteNotFound
	}
	key := "cancel:" + model.PlanKey(rec.Plan)
	if p.dedup != nil && p.dedup.AlreadyExecuted(key) {
		return model.ErrDuplicateCommand
	}
	if rec.State == model.RouteIdle {
		return model.ErrRouteNotFound
	}
	_ = p.cancelWriteback(id)
	_ = p.setState(id, model.RouteIdle)
	if p.interlock != nil {
		p.interlock.DropActive(id)
		_ = p.interlock.ReleaseRouteResources(rec.Plan)
	}
	for _, req := range rec.Plan.Switches {
		_ = p.switches.Unlock(req.ID)
	}
	var hash uint64
	if p.dedup != nil {
		hash = p.dedup.MarkExecuted(key)
	}
	_ = p.writeJournal("route_cancel", id, key, hash)
	return nil
}
func (p *Planner) cancelWriteback(id model.RouteID) error {
	if p.cancelSink == nil {
		return nil
	}
	return p.cancelSink.Writeback(id, "cancelled")
}
