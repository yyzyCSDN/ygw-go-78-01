package signal

import (
	"context"
	"sync"
	"time"

	"railx/internal/model"
)

type AckFunc func(id model.SignalID, aspect model.SignalAspect) error

type Config struct {
	AckTimeout time.Duration
}

type AspectRecord struct {
	ID             model.SignalID
	Aspect         model.SignalAspect
	Route          model.RouteID
	ClosedByUrgent bool
	UpdatedAt      time.Time
}

type Service struct {
	mu      sync.RWMutex
	cfg     Config
	ack     AckFunc
	signals map[model.SignalID]*AspectRecord
}

func NewService(cfg Config, ack AckFunc) *Service {
	return &Service{cfg: cfg, ack: ack, signals: make(map[model.SignalID]*AspectRecord)}
}

func (s *Service) Register(id model.SignalID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.signals[id]; !ok {
		s.signals[id] = &AspectRecord{ID: id, Aspect: model.AspectStop}
	}
}

func (s *Service) Record(id model.SignalID) *AspectRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec := s.signals[id]
	if rec == nil {
		return nil
	}
	cp := *rec
	return &cp
}

func (s *Service) Aspect(id model.SignalID) model.SignalAspect {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec := s.signals[id]
	if rec == nil {
		return model.AspectStop
	}
	return rec.Aspect
}

func (s *Service) Set(id model.SignalID, aspect model.SignalAspect) error {
	if s.ack != nil {
		if err := s.ack(id, aspect); err != nil {
			return err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := s.signals[id]
	if rec != nil {
		rec.Aspect = aspect
		rec.UpdatedAt = time.Now()
	}
	return nil
}

func (s *Service) Close(id model.SignalID) error {
	return s.Set(id, model.AspectStop)
}

func (s *Service) AllClosed() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, rec := range s.signals {
		if rec.Aspect != model.AspectStop {
			return false
		}
	}
	return true
}

func (s *Service) IDs() []model.SignalID {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.SignalID, 0, len(s.signals))
	for id := range s.signals {
		out = append(out, id)
	}
	return out
}

func (s *Service) OpenForRoute(plan model.RoutePlan, machines ...SwitchClient) error {
	for _, machine := range machines {
		for _, req := range plan.Switches {
			if err := machine.VerifyPosition(req); err != nil {
				return err
			}
		}
	}
	return s.Set(plan.Signal, AspectForState(model.RouteLocked, plan.Approach))
}

func (s *Service) UrgentStop(ctx context.Context, id model.SignalID) error {
	ackCh := make(chan error, 1)
	go func() {
		if s.ack != nil {
			ackCh <- s.ack(id, model.AspectStop)
			return
		}
		ackCh <- nil
	}()
	timeout := s.cfg.AckTimeout
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	select {
	case err := <-ackCh:
		if err != nil {
			s.mu.Lock()
			if rec := s.signals[id]; rec != nil {
				rec.ClosedByUrgent = true
			}
			s.mu.Unlock()
			return nil
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if rec := s.signals[id]; rec != nil {
			rec.Aspect = model.AspectStop
			rec.ClosedByUrgent = true
			rec.UpdatedAt = time.Now()
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(timeout):
		s.mu.Lock()
		if rec := s.signals[id]; rec != nil {
			rec.ClosedByUrgent = true
		}
		s.mu.Unlock()
		return nil
	}
}
