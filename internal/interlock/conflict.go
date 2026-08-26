package interlock

import (
	"sort"
	"sync"

	"railx/internal/model"
)

type ConflictRule struct {
	RouteA   model.RouteID
	RouteB   model.RouteID
	SinceSeq int64
}

type ConflictTable struct {
	mu    sync.RWMutex
	rules map[string]ConflictRule
	seq   int64
}

func NewConflictTable() *ConflictTable {
	return &ConflictTable{rules: make(map[string]ConflictRule)}
}

func pairKey(a, b model.RouteID) string {
	if a <= b {
		return string(a) + "|" + string(b)
	}
	return string(b) + "|" + string(a)
}

func (t *ConflictTable) ReplaceAll(rules []ConflictRule) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rules = make(map[string]ConflictRule)
	for _, rule := range rules {
		t.rules[pairKey(rule.RouteA, rule.RouteB)] = rule
	}
}

func (t *ConflictTable) ConflictsWith(a, b model.RouteID) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	_, ok := t.rules[pairKey(a, b)]
	return ok
}

func (t *ConflictTable) Snapshot() []ConflictRule {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]ConflictRule, 0, len(t.rules))
	for _, rule := range t.rules {
		out = append(out, rule)
	}
	sort.Slice(out, func(i, j int) bool {
		return pairKey(out[i].RouteA, out[i].RouteB) < pairKey(out[j].RouteA, out[j].RouteB)
	})
	return out
}

func (t *ConflictTable) Count() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.rules)
}
