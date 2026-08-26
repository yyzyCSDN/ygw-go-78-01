package signal_test

import (
	"context"
	"testing"
	"time"

	"railx/internal/interlock"
	"railx/internal/model"
	"railx/internal/signal"
)

type v09HangAck struct{}

func (v09HangAck) ack(id model.SignalID, aspect model.SignalAspect) error {
	time.Sleep(5 * time.Second)
	return nil
}

func TestUrgentStopTimeoutNotSwallowed(t *testing.T) {
	service := signal.NewService(signal.Config{AckTimeout: 30 * time.Millisecond}, v09HangAck{}.ack)
	service.Register("S1")
	ic := interlock.NewService(interlock.Options{Signals: service})
	if err := ic.EmergencyShutdown(context.Background()); err == nil {
		t.Fatal("urgent stop timeout must be reported")
	}
	if ic.AllClosed() {
		t.Fatal("system must not report all closed after a failed urgent stop")
	}
}
