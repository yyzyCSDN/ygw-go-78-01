package track

import (
	"sync"

	"railx/internal/model"
)

type CancelStore interface {
	Writeback(routeID model.RouteID, state string) error
}

type OccupancyStore struct {
	mu     sync.Mutex
	closed bool
	rows   map[model.RouteID]string
	writes int64
}

func NewOccupancyStore() *OccupancyStore {
	return &OccupancyStore{rows: make(map[model.RouteID]string)}
}

func (o *OccupancyStore) Close() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.closed = true
}

func (o *OccupancyStore) Open() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.closed = false
}

func (o *OccupancyStore) Writeback(routeID model.RouteID, state string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if routeID == "" {
		return model.ErrRouteNotFound
	}
	if state != "cancelled" && state != "locked" && state != "unlocked" {
		return model.ErrInvalidPlan
	}
	if o.closed {
		return model.ErrWritebackFailed
	}
	o.rows[routeID] = state
	o.writes++
	return nil
}

func (o *OccupancyStore) WriteCount() int64 {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.writes
}

type Service struct {
	mu     sync.RWMutex
	table  *Table
	latest *Snapshot
	boot   *Snapshot
	seq    int64
	store  CancelStore
}

func NewService(sections []model.SectionID, store CancelStore) *Service {
	table := NewTable()
	table.Register(sections)
	return NewServiceFromTable(table, store)
}

func NewServiceFromTable(table *Table, store CancelStore) *Service {
	svc := &Service{table: table, store: store}
	svc.latest = SnapshotFromTable(table, 1)
	svc.boot = SnapshotFromTable(table, 0)
	return svc
}

func (s *Service) Table() *Table {
	return s.table
}

func (s *Service) Scan() *Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	snap := SnapshotFromTable(s.table, s.seq)
	// Keep the cached snapshot in step with the latest scan so that
	// Snapshot()/Sweep() never report occupancy older than the table.
	s.latest = snap
	return snap
}

func (s *Service) Apply(snap *Snapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applyLocked(snap)
}

func (s *Service) applyLocked(snap *Snapshot) error {
	if snap == nil {
		return nil
	}
	// Write back the supplied snapshot, not the cached s.latest. Using the
	// cached snapshot here reverts fresh occupancy (boundary sections included)
	// back to whatever was cached when the snapshot was taken.
	for _, entry := range snap.Entries {
		rec := &SectionRecord{
			ID:      entry.Section,
			State:   entry.State,
			TrainID: entry.TrainID,
			Seq:     entry.Seq,
			Locked:  entry.Locked,
		}
		if err := s.table.Apply(rec); err != nil {
			return err
		}
	}
	return nil
}
func (s *Service) Snapshot() *Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.latest
}

func (s *Service) Boot() *Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.boot
}

func (s *Service) CaptureBoot() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.boot = SnapshotFromTable(s.table, s.seq)
}

func (s *Service) Rebase(entries []Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := NewSnapshot(s.latest.Seq + 1)
	next.Entries = append(next.Entries, s.latest.Entries...)
	for idx, entry := range next.Entries {
		next.byID[entry.Section] = idx
	}
	for _, entry := range entries {
		if entry.Section == "" {
			return model.ErrUnknownSection
		}
		rec := &SectionRecord{
			ID:      entry.Section,
			State:   entry.State,
			TrainID: entry.TrainID,
			Seq:     entry.Seq,
			Locked:  entry.Locked,
		}
		if err := s.table.Apply(rec); err != nil {
			return err
		}
		next.append(entry)
	}
	if !next.Equals(s.latest) {
		s.latest = next
		s.seq = next.Seq
	}
	return nil
}

func (s *Service) Status(id model.SectionID) (*SectionRecord, error) {
	rec, ok := s.table.Status(id)
	if !ok {
		return nil, model.ErrUnknownSection
	}
	if rec == nil {
		return nil, model.ErrUnknownSection
	}
	return rec, nil
}
