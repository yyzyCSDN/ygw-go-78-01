package track

import (
	"sync"

	"railx/internal/model"
)

type SectionRecord struct {
	ID      model.SectionID
	State   model.SectionState
	TrainID string
	Seq     int64
	Locked  bool
}

type Table struct {
	mu      sync.RWMutex
	records map[model.SectionID]*SectionRecord
	order   []model.SectionID
}

func NewTable() *Table {
	return &Table{records: make(map[model.SectionID]*SectionRecord)}
}

func (t *Table) Register(ids []model.SectionID) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, id := range ids {
		if _, ok := t.records[id]; ok {
			continue
		}
		t.records[id] = &SectionRecord{ID: id, State: model.SectionClear}
		t.order = append(t.order, id)
	}
}

func (t *Table) Status(id model.SectionID) (*SectionRecord, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	rec, ok := t.records[id]
	if !ok {
		return nil, false
	}
	cp := *rec
	return &cp, true
}

func (t *Table) Apply(rec *SectionRecord) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	cur, ok := t.records[rec.ID]
	if !ok {
		return model.ErrUnknownSection
	}
	cur.State = rec.State
	cur.TrainID = rec.TrainID
	cur.Seq = rec.Seq
	cur.Locked = rec.Locked
	return nil
}

func (t *Table) SetOccupied(id model.SectionID, trainID string, seq int64) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	rec, ok := t.records[id]
	if !ok {
		return model.ErrUnknownSection
	}
	if !model.CanTransitionSection(rec.State, model.SectionOccupied) {
		return model.ErrSectionLocked
	}
	rec.State = model.SectionOccupied
	rec.TrainID = trainID
	rec.Seq = seq
	return nil
}

func (t *Table) SetClear(id model.SectionID, seq int64) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	rec, ok := t.records[id]
	if !ok {
		return model.ErrUnknownSection
	}
	if !model.CanTransitionSection(rec.State, model.SectionClear) {
		return model.ErrSectionLocked
	}
	rec.State = model.SectionClear
	rec.TrainID = ""
	rec.Seq = seq
	return nil
}

func (t *Table) Lock(id model.SectionID) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	rec, ok := t.records[id]
	if !ok {
		return model.ErrUnknownSection
	}
	if !model.CanTransitionSection(rec.State, model.SectionLocked) {
		return model.ErrSectionLocked
	}
	rec.Locked = true
	return nil
}

func (t *Table) Unlock(id model.SectionID) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	rec, ok := t.records[id]
	if !ok {
		return model.ErrUnknownSection
	}
	if !rec.Locked {
		return model.ErrSectionLocked
	}
	rec.Locked = false
	return nil
}

func (t *Table) Len() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.order)
}

func (t *Table) rows() []*SectionRecord {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]*SectionRecord, 0, len(t.order))
	for _, id := range t.order {
		rec := t.records[id]
		cp := *rec
		out = append(out, &cp)
	}
	return out
}

func (t *Table) Snapshot(seq int64) *Snapshot {
	return SnapshotFromTable(t, seq)
}
