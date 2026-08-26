package signal

import (
	"testing"
	"time"

	"railx/internal/model"
)

type okAck struct{}

func (okAck) ack(id model.SignalID, aspect model.SignalAspect) error {
	return nil
}

func TestOpenClose(t *testing.T) {
	service := NewService(Config{AckTimeout: time.Second}, okAck{}.ack)
	service.Register("S1")
	if err := service.Set("S1", model.AspectProceed); err != nil {
		t.Fatal(err)
	}
	if service.Aspect("S1") != model.AspectProceed {
		t.Fatalf("aspect = %v, want proceed", service.Aspect("S1"))
	}
	if err := service.Close("S1"); err != nil {
		t.Fatal(err)
	}
	if service.Aspect("S1") != model.AspectStop {
		t.Fatalf("aspect = %v, want stop", service.Aspect("S1"))
	}
	if !service.AllClosed() {
		t.Fatal("all signals must be closed")
	}
}

func TestRecordCopy(t *testing.T) {
	service := NewService(Config{AckTimeout: time.Second}, okAck{}.ack)
	service.Register("S2")
	rec := service.Record("S2")
	if rec == nil || rec.Aspect != model.AspectStop {
		t.Fatalf("record = %+v", rec)
	}
	if service.Record("S9") != nil {
		t.Fatal("unknown signal record must be nil")
	}
}

func TestAspectForState(t *testing.T) {
	if AspectForState(model.RouteLocked, true) != model.AspectProceed {
		t.Fatal("locked approach route must show proceed")
	}
	if AspectForState(model.RouteIdle, true) != model.AspectStop {
		t.Fatal("idle route must show stop")
	}
}
