package record_test

import (
	"testing"

	"railx/internal/dedup"
	"railx/internal/model"
	"railx/internal/record"
)

func TestEventHandleClosed(t *testing.T) {
	journal := record.NewJournal(t.TempDir())
	for i := 0; i < 3; i++ {
		if err := journal.WriteEvent("route_set", model.RouteID("R1"), "x", uint64(i)); err != nil {
			t.Fatal(err)
		}
	}
	table := dedup.NewTable()
	table.MarkExecuted("cancel:R1")
	if err := table.Flush(journal); err != nil {
		t.Fatal(err)
	}
	if got := journal.HandleCount(); got != 0 {
		t.Fatalf("open handles = %d, want 0", got)
	}
}
