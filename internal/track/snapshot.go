package track

import "railx/internal/model"

type Entry struct {
	Section model.SectionID
	State   model.SectionState
	TrainID string
	Seq     int64
	Locked  bool
}

type Snapshot struct {
	Seq     int64
	Entries []Entry
	byID    map[model.SectionID]int
}

func NewSnapshot(seq int64) *Snapshot {
	return &Snapshot{Seq: seq, byID: make(map[model.SectionID]int)}
}

func SnapshotFromTable(table *Table, seq int64) *Snapshot {
	rows := table.rows()
	snap := NewSnapshot(seq)
	for _, row := range rows {
		snap.append(entryFromRecord(row))
	}
	return snap
}

func entryFromRecord(row *SectionRecord) Entry {
	return Entry{
		Section: row.ID,
		State:   row.State,
		TrainID: row.TrainID,
		Seq:     row.Seq,
		Locked:  row.Locked,
	}
}

func (s *Snapshot) append(entry Entry) {
	if idx, ok := s.byID[entry.Section]; ok {
		s.Entries[idx] = entry
		return
	}
	s.byID[entry.Section] = len(s.Entries)
	s.Entries = append(s.Entries, entry)
}

func (s *Snapshot) Get(id model.SectionID) (Entry, bool) {
	idx, ok := s.byID[id]
	if !ok {
		return Entry{}, false
	}
	return s.Entries[idx], true
}

func (s *Snapshot) Equals(other *Snapshot) bool {
	if other == nil || len(s.Entries) != len(other.Entries) {
		return false
	}
	for _, entry := range s.Entries {
		got, ok := other.Get(entry.Section)
		if !ok || got.State != entry.State || got.TrainID != entry.TrainID || got.Seq != entry.Seq || got.Locked != entry.Locked {
			return false
		}
	}
	return true
}
