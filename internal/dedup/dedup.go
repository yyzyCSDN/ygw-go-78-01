package dedup

import (
	"sync"

	"github.com/cespare/xxhash/v2"

	"railx/internal/model"
	"railx/internal/record"
)

type Table struct {
	mu   sync.RWMutex
	seen map[string]uint64
	seq  int64
}

func NewTable() *Table {
	return &Table{seen: make(map[string]uint64)}
}

func Hash(key string) uint64 {
	return xxhash.Sum64String(key)
}

func (t *Table) AlreadyExecuted(key string) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	_, ok := t.seen[key]
	return ok
}

func (t *Table) MarkExecuted(key string) uint64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.seq++
	hash := Hash(key)
	t.seen[key] = hash
	return hash
}

func (t *Table) Flush(journal *record.Journal) error {
	if journal == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.seen) == 0 {
		return journal.CloseIdle()
	}
	for key := range t.seen {
		if err := journal.WriteEvent(model.EventDedup, "", key, t.seen[key]); err != nil {
			return err
		}
	}
	return journal.CloseIdle()
}

func (t *Table) Count() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.seen)
}
