package route

import (
	"sync"
	"time"

	"railx/internal/dedup"
	"railx/internal/interlock"
	"railx/internal/model"
	"railx/internal/record"
	sw "railx/internal/switch"
	"railx/internal/track"
)

type Record struct {
	ID        model.RouteID
	State     model.RouteState
	Plan      model.RoutePlan
	LockedAt  time.Time
	CancelSeq int64
}

type StateStore struct {
	mu     sync.RWMutex
	states map[model.RouteID]*Record
}

func NewStateStore() *StateStore {
	return &StateStore{states: make(map[model.RouteID]*Record)}
}

func (ss *StateStore) Get(id model.RouteID) (*Record, bool) {
	ss.mu.RLock()
	defer ss.mu.RUnlock()
	rec, ok := ss.states[id]
	if !ok {
		return nil, false
	}
	cp := *rec
	return &cp, true
}

func (ss *StateStore) Save(rec *Record) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	cp := *rec
	ss.states[rec.ID] = &cp
}

func (ss *StateStore) All() []*Record {
	ss.mu.RLock()
	defer ss.mu.RUnlock()
	out := make([]*Record, 0, len(ss.states))
	for _, rec := range ss.states {
		cp := *rec
		out = append(out, &cp)
	}
	return out
}

type Options struct {
	Interlock      *interlock.Service
	Switches       *sw.Machine
	Journal        *record.Journal
	Dedup          *dedup.Table
	CancelSink     track.CancelStore
	SettingTimeout time.Duration
}

type Planner struct {
	mu             sync.RWMutex
	interlock      *interlock.Service
	switches       *sw.Machine
	journal        *record.Journal
	dedup          *dedup.Table
	cancelSink     track.CancelStore
	state          *StateStore
	settingTimeout time.Duration
	allowedCache   map[model.RouteID]bool
}

func NewPlanner(opts Options) *Planner {
	p := &Planner{
		interlock:      opts.Interlock,
		switches:       opts.Switches,
		journal:        opts.Journal,
		dedup:          opts.Dedup,
		cancelSink:     opts.CancelSink,
		state:          NewStateStore(),
		settingTimeout: opts.SettingTimeout,
		allowedCache:   make(map[model.RouteID]bool),
	}
	if opts.Interlock != nil {
		opts.Interlock.SetOnUpgrade(func() {
			p.mu.Lock()
			p.allowedCache = make(map[model.RouteID]bool)
			p.mu.Unlock()
		})
	}
	return p
}

func (p *Planner) State(id model.RouteID) model.RouteState {
	rec, ok := p.state.Get(id)
	if !ok {
		return model.RouteIdle
	}
	return rec.State
}

func (p *Planner) Record(id model.RouteID) *Record {
	rec, ok := p.state.Get(id)
	if !ok {
		return nil
	}
	return rec
}

func (p *Planner) ActiveIDs() []model.RouteID {
	out := make([]model.RouteID, 0)
	for _, rec := range p.state.All() {
		if rec.State == model.RouteIdle {
			continue
		}
		out = append(out, rec.ID)
	}
	return out
}

func (p *Planner) CanSet(plan model.RoutePlan) error {
	p.mu.RLock()
	cached := p.allowedCache[plan.ID]
	p.mu.RUnlock()
	if cached {
		return nil
	}
	active := p.ActiveIDs()
	for _, other := range active {
		if other == plan.ID {
			continue
		}
		if err := p.interlock.CheckConflict(plan.ID, other); err != nil {
			return err
		}
	}
	return nil
}
func (p *Planner) SetRoute(plan model.RoutePlan) error {
	if err := model.ValidatePlan(plan); err != nil {
		return err
	}
	if err := p.CanSet(plan); err != nil {
		return err
	}
	rec := &Record{ID: plan.ID, Plan: plan, State: model.RouteSetting}
	p.state.Save(rec)
	if err := p.interlock.LockRouteResources(plan); err != nil {
		_ = p.setState(plan.ID, model.RouteIdle)
		return err
	}
	if err := p.settingFlow(plan); err != nil {
		_ = p.setState(plan.ID, model.RouteIdle)
		return err
	}
	if err := p.interlock.VerifySwitchesLocked(plan); err != nil {
		_ = p.setState(plan.ID, model.RouteIdle)
		return err
	}
	rec.State = model.RouteLocked
	rec.LockedAt = time.Now()
	p.state.Save(rec)
	p.interlock.SetActive(plan)
	p.mu.Lock()
	p.allowedCache[plan.ID] = true
	p.mu.Unlock()
	if err := p.interlock.OpenSignal(plan); err != nil {
		_ = p.setState(plan.ID, model.RouteIdle)
		return err
	}
	_ = p.writeJournal("route_set", plan.ID, plan.Direction, 0)
	return nil
}

func (p *Planner) setState(id model.RouteID, state model.RouteState) error {
	rec, ok := p.state.Get(id)
	if !ok {
		return model.ErrRouteNotFound
	}
	if !model.CanTransitionRoute(rec.State, state) {
		return model.ErrRouteBusy
	}
	rec.State = state
	p.state.Save(rec)
	return nil
}

func (p *Planner) writeJournal(kind string, routeID model.RouteID, detail string, hash uint64) error {
	if p.journal == nil {
		return nil
	}
	return p.journal.WriteEvent(kind, routeID, detail, hash)
}
