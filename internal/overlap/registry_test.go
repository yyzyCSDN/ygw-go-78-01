package overlap

import (
	"testing"

	"railx/internal/model"
)

func TestRegistryLookup(t *testing.T) {
	reg := NewRegistry([]Definition{{ID: "OV1", Sections: []model.SectionID{"T6"}}})
	if reg.Count() != 1 {
		t.Fatalf("count = %d, want 1", reg.Count())
	}
	sections := reg.Sections("OV1")
	if len(sections) != 1 || sections[0] != "T6" {
		t.Fatalf("sections = %v", sections)
	}
	if reg.Sections("OV9") != nil {
		t.Fatal("unknown overlap must return nil")
	}
}

func TestRegistryLockUnknown(t *testing.T) {
	reg := NewRegistry(nil)
	if err := reg.Lock("OV9", "R1"); err == nil {
		t.Fatal("locking unknown overlap must error")
	}
	if err := reg.Unlock("OV9"); err == nil {
		t.Fatal("unlocking unknown overlap must error")
	}
	if reg.Holder("OV9") != "" {
		t.Fatal("unknown overlap holder must be empty")
	}
}

func TestRegistryUnlockIdempotent(t *testing.T) {
	reg := NewRegistry([]Definition{{ID: "OV1", Sections: []model.SectionID{"T6"}}})
	if err := reg.Unlock("OV1"); err != nil {
		t.Fatal(err)
	}
	if reg.IsLocked("OV1") {
		t.Fatal("overlap must be unlocked")
	}
}

// TestRegistryLockPersists guards against a regression where Lock copied the
// stored Section value, mutated the copy, and never wrote it back. That left
// IsLocked reporting false after a successful Lock, so a neighbouring route's
// overlap-free check passed and a train could enter the protection section.
func TestRegistryLockPersists(t *testing.T) {
	reg := NewRegistry([]Definition{{ID: "OV1", Sections: []model.SectionID{"T6"}}})
	if reg.IsLocked("OV1") {
		t.Fatal("overlap must start unlocked")
	}
	if err := reg.Lock("OV1", "R1"); err != nil {
		t.Fatal(err)
	}
	if !reg.IsLocked("OV1") {
		t.Fatal("overlap must be locked after Lock")
	}
	if got := reg.Holder("OV1"); got != "R1" {
		t.Fatalf("holder = %q, want R1", got)
	}
	// Unlock must then clear the persisted state.
	if err := reg.Unlock("OV1"); err != nil {
		t.Fatal(err)
	}
	if reg.IsLocked("OV1") {
		t.Fatal("overlap must be unlocked after Unlock")
	}
	if got := reg.Holder("OV1"); got != "" {
		t.Fatalf("holder = %q, want empty", got)
	}
}
