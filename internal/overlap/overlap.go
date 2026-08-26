package overlap

import (
	"sync"

	"railx/internal/model"
)

type Definition struct {
	ID       model.OverlapID
	Sections []model.SectionID
}

type Section struct {
	ID       model.OverlapID
	Sections []model.SectionID
	Locked   bool
	Holder   model.RouteID
}

type Registry struct {
	mu       sync.RWMutex
	sections map[model.OverlapID]*Section
}

func NewRegistry(defs []Definition) *Registry {
	r := &Registry{sections: make(map[model.OverlapID]*Section)}
	for _, def := range defs {
		r.sections[def.ID] = &Section{ID: def.ID, Sections: def.Sections}
	}
	return r
}

func (r *Registry) Sections(id model.OverlapID) []model.SectionID {
	r.mu.RLock()
	defer r.mu.RUnlock()
	sec := r.sections[id]
	if sec == nil {
		return nil
	}
	out := make([]model.SectionID, len(sec.Sections))
	copy(out, sec.Sections)
	return out
}

func (r *Registry) Lock(id model.OverlapID, holder model.RouteID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	sec := r.sections[id]
	if sec == nil {
		return model.ErrUnknownSection
	}
	if len(sec.Sections) == 0 {
		return model.ErrUnknownSection
	}
	if sec.Locked {
		if sec.Holder != holder {
			return model.ErrOverlapBusy
		}
		return nil
	}
	sec.Locked = true
	sec.Holder = holder
	return nil
}

func (r *Registry) Unlock(id model.OverlapID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	sec := r.sections[id]
	if sec == nil {
		return model.ErrUnknownSection
	}
	sec.Locked = false
	sec.Holder = ""
	return nil
}

func (r *Registry) IsLocked(id model.OverlapID) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	sec := r.sections[id]
	return sec != nil && sec.Locked
}

func (r *Registry) Holder(id model.OverlapID) model.RouteID {
	r.mu.RLock()
	defer r.mu.RUnlock()
	sec := r.sections[id]
	if sec == nil {
		return ""
	}
	return sec.Holder
}

func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.sections)
}
