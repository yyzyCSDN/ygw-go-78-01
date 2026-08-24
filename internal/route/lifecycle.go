package route

import (
	"railx/internal/model"
)

func (p *Planner) Unlock(id model.RouteID) error {
	rec, ok := p.state.Get(id)
	if !ok {
		return model.ErrRouteNotFound
	}
	if rec.State != model.RouteLocked && rec.State != model.RouteOccupied && rec.State != model.RouteClearing {
		return model.ErrRouteNotFound
	}
	rec.State = model.RouteClearing
	p.state.Save(rec)
	for _, req := range rec.Plan.Switches {
		_ = p.switches.Unlock(req.ID)
	}
	if p.interlock != nil {
		if _, ok := p.interlock.Active(id); !ok {
			return model.ErrRouteNotFound
		}
		p.interlock.DropActive(id)
		_ = p.interlock.ReleaseRouteResources(rec.Plan)
	}
	_ = p.setState(id, model.RouteIdle)
	_ = p.writeJournal("route_unlock", id, "", 0)
	if p.dedup != nil {
		_ = p.dedup.Flush(p.journal)
	}
	return nil
}

func (p *Planner) OnTrainEnter(id model.RouteID) error {
	rec, ok := p.state.Get(id)
	if !ok {
		return model.ErrRouteNotFound
	}
	if rec.State != model.RouteLocked {
		return model.ErrRouteNotFound
	}
	if err := p.setState(id, model.RouteOccupied); err != nil {
		return err
	}
	_ = p.writeJournal("route_occupied", id, "", 0)
	return nil
}
