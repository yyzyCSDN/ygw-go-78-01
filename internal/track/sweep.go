package track

import "railx/internal/model"

type SweepResult struct {
	Clear    []model.SectionID
	Occupied []model.SectionID
	Locked   []model.SectionID
}

func Sweep(snap *Snapshot) SweepResult {
	var result SweepResult
	if snap == nil {
		return result
	}
	for _, entry := range snap.Entries {
		switch {
		case entry.Locked:
			result.Locked = append(result.Locked, entry.Section)
		case entry.State == model.SectionOccupied:
			result.Occupied = append(result.Occupied, entry.Section)
		default:
			result.Clear = append(result.Clear, entry.Section)
		}
	}
	return result
}

func (s *Service) Sweep() SweepResult {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return Sweep(s.latest)
}

func (s *Service) SectionCount() int {
	return s.table.Len()
}
