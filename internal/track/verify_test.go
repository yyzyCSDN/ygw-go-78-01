package track_test

import (
	"testing"

	"railx/internal/interlock"
	"railx/internal/model"
	"railx/internal/overlap"
	"railx/internal/signal"
	sw "railx/internal/switch"
	"railx/internal/track"
)

func TestTrackNotOverwrittenByStaleSnapshot(t *testing.T) {
	trk := track.NewService([]model.SectionID{"T1", "T2"}, nil)
	ic := interlock.NewService(interlock.Options{
		Track:    trk,
		Overlaps: overlap.NewRegistry(nil),
		Switches: sw.NewMachine(sw.Config{}, nil),
		Signals:  signal.NewService(signal.Config{}, nil),
	})
	first := trk.Scan()
	if err := trk.Apply(first); err != nil {
		t.Fatal(err)
	}
	if err := trk.Table().SetOccupied("T1", "train-1", 10); err != nil {
		t.Fatal(err)
	}
	if err := trk.Table().SetOccupied("T2", "train-2", 11); err != nil {
		t.Fatal(err)
	}
	if err := ic.RefreshOccupancy(); err != nil {
		t.Fatal(err)
	}
	rec, err := trk.Status("T2")
	if err != nil {
		t.Fatal(err)
	}
	if rec.State != model.SectionOccupied {
		t.Fatalf("boundary section T2 state = %v, want occupied", rec.State)
	}
	rec1, err1 := trk.Status("T1")
	if err1 != nil {
		t.Fatal(err1)
	}
	if rec1.State != model.SectionOccupied {
		t.Fatalf("section T1 state = %v, want occupied", rec1.State)
	}
}
