package route

import (
	"railx/internal/model"
	"railx/internal/track"
)

func (p *Planner) Rebuild(trackSvc *track.Service) error {
	snap := trackSvc.Snapshot()
	records := p.state.All()
	for _, rec := range records {
		if rec.State != model.RouteLocked && rec.State != model.RouteOccupied {
			continue
		}
		if !routeBlocked(rec, snap) {
			continue
		}
		rec.State = model.RouteLocked
		for _, req := range rec.Plan.Switches {
			_ = p.switches.ThrowAndConfirm(req)
			_ = p.switches.Lock(req.ID)
		}
		p.state.Save(rec)
		if p.interlock != nil {
			p.interlock.SetActive(rec.Plan)
		}
		_ = p.writeJournal("route_recovered", rec.ID, "blocked", 0)
	}
	return nil
}

func routeBlocked(rec *Record, snap *track.Snapshot) bool {
	for _, sec := range rec.Plan.Sections {
		entry, ok := snap.Get(sec)
		if !ok {
			return true
		}
		if entry.State == model.SectionOccupied {
			return true
		}
	}
	return false
}
