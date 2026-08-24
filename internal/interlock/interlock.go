package interlock

import (
	"context"
	"sync"

	"railx/internal/model"
	"railx/internal/overlap"
	"railx/internal/signal"
	sw "railx/internal/switch"
	"railx/internal/track"
)

type Options struct {
	Track    *track.Service
	Overlaps *overlap.Registry
	Switches *sw.Machine
	Signals  *signal.Service
}

type Service struct {
	mu            sync.RWMutex
	track         *track.Service
	overlaps      *overlap.Registry
	switches      *sw.Machine
	signals       *signal.Service
	conflicts     *ConflictTable
	active        map[model.RouteID]model.RoutePlan
	allClosed     bool
	onUpgrade     func()
	clearCount    int
	occupiedCount int
}

func NewService(opts Options) *Service {
	return &Service{
		track:     opts.Track,
		overlaps:  opts.Overlaps,
		switches:  opts.Switches,
		signals:   opts.Signals,
		conflicts: NewConflictTable(),
		active:    make(map[model.RouteID]model.RoutePlan),
	}
}

func (s *Service) SetOnUpgrade(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onUpgrade = fn
}

func (s *Service) ConflictTable() *ConflictTable {
	return s.conflicts
}

func (s *Service) CheckSectionClear(id model.SectionID) error {
	rec, err := s.checkSection(id)
	if err != nil {
		return err
	}
	if rec.State == model.SectionOccupied {
		return model.ErrSectionOccupied
	}
	if rec.Locked {
		return model.ErrSectionLocked
	}
	return nil
}

func (s *Service) checkSection(id model.SectionID) (*track.SectionRecord, error) {
	rec, err := s.track.Status(id)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, model.ErrUnknownSection
	}
	return rec, nil
}

func (s *Service) CheckOverlapFree(id model.OverlapID) error {
	if s.overlaps.IsLocked(id) {
		return model.ErrOverlapBusy
	}
	return nil
}

func (s *Service) CheckConflict(routeA, routeB model.RouteID) error {
	if s.conflicts.ConflictsWith(routeA, routeB) {
		return model.ErrConflict
	}
	return nil
}

func (s *Service) LockRouteResources(plan model.RoutePlan) error {
	for _, sec := range plan.Sections {
		if err := s.CheckSectionClear(sec); err != nil {
			return err
		}
		if err := s.track.Table().Lock(sec); err != nil {
			return err
		}
	}
	for _, req := range plan.Switches {
		state := s.switches.State(req.ID)
		if state == model.SwitchLocked || state == model.SwitchMoving {
			return model.ErrSwitchMoving
		}
	}
	if plan.Overlap != "" {
		if err := s.CheckOverlapFree(plan.Overlap); err != nil {
			return err
		}
		if err := s.overlaps.Lock(plan.Overlap, plan.ID); err != nil {
			return err
		}
		if err := s.verifyOverlapLocked(plan); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) verifyOverlapLocked(plan model.RoutePlan) error {
	if plan.Overlap == "" {
		return nil
	}
	parts := s.overlaps.Sections(plan.Overlap)
	if len(parts) == 0 {
		return model.ErrUnknownSection
	}
	if !s.overlaps.IsLocked(plan.Overlap) {
		return model.ErrOverlapBusy
	}
	if s.overlaps.Holder(plan.Overlap) != plan.ID {
		return model.ErrOverlapBusy
	}
	for _, part := range parts {
		if err := s.CheckSectionClear(part); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ReleaseRouteResources(plan model.RoutePlan) error {
	for _, sec := range plan.Sections {
		_ = s.track.Table().Unlock(sec)
	}
	if plan.Overlap != "" {
		_ = s.overlaps.Unlock(plan.Overlap)
	}
	return nil
}

func (s *Service) OpenSignal(plan model.RoutePlan) error {
	return s.signals.OpenForRoute(plan, s.switches)
}

func (s *Service) RefreshOccupancy() error {
	// Scan captures the latest occupancy from the table; Apply writes that
	// snapshot back. Using Snapshot() here would replay the stale cached
	// snapshot and revert fresh occupancy (boundary sections included) to the
	// old clear state, so a section with a train on it reads as clear and a
	// route can be set against it.
	if err := s.track.Apply(s.track.Scan()); err != nil {
		return err
	}
	return nil
}
func (s *Service) SectionSummary() map[string]int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return map[string]int{"clear": s.clearCount, "occupied": s.occupiedCount}
}

func (s *Service) UpgradeSignal(id model.SignalID, aspect model.SignalAspect, rules []ConflictRule) error {
	if err := s.signals.Set(id, aspect); err != nil {
		return err
	}
	if err := s.applyConflictRules(rules); err != nil {
		return err
	}
	s.mu.Lock()
	onUpgrade := s.onUpgrade
	s.mu.Unlock()
	if onUpgrade != nil {
		onUpgrade()
	}
	return nil
}

func (s *Service) applyConflictRules(rules []ConflictRule) error {
	if len(rules) == 0 {
		return nil
	}
	seen := make(map[string]bool)
	for _, rule := range rules {
		if rule.RouteA == "" || rule.RouteB == "" {
			return model.ErrInvalidPlan
		}
		key := pairKey(rule.RouteA, rule.RouteB)
		if seen[key] {
			return model.ErrInvalidPlan
		}
		seen[key] = true
	}
	s.conflicts.ReplaceAll(rules)
	return nil
}

func (s *Service) EmergencyShutdown(ctx context.Context) error {
	ids := s.signalIDs()
	var first error
	for _, id := range ids {
		if err := s.signals.UrgentStop(ctx, id); err != nil && first == nil {
			first = err
		}
	}
	if first != nil {
		return first
	}
	s.mu.Lock()
	s.allClosed = true
	s.mu.Unlock()
	return nil
}

func (s *Service) AllClosed() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.allClosed
}

func (s *Service) SetActive(plan model.RoutePlan) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.active[plan.ID] = plan
}

func (s *Service) DropActive(routeID model.RouteID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.active, routeID)
}

func (s *Service) Active(routeID model.RouteID) (model.RoutePlan, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	plan, ok := s.active[routeID]
	return plan, ok
}

func (s *Service) ActiveIDs() []model.RouteID {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.RouteID, 0, len(s.active))
	for id := range s.active {
		out = append(out, id)
	}
	return out
}

func (s *Service) signalIDs() []model.SignalID {
	if s.signals == nil {
		return nil
	}
	return s.signals.IDs()
}
