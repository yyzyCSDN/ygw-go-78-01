package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"time"

	"railx/internal/dedup"
	"railx/internal/interlock"
	"railx/internal/model"
	"railx/internal/overlap"
	"railx/internal/record"
	"railx/internal/route"
	"railx/internal/signal"
	sw "railx/internal/switch"
	"railx/internal/track"
)

type hardwareConfirmer struct {
	failNext map[model.SwitchID]bool
}

func newHardwareConfirmer() *hardwareConfirmer {
	return &hardwareConfirmer{failNext: make(map[model.SwitchID]bool)}
}

func (h *hardwareConfirmer) Confirm(id model.SwitchID, want model.SwitchPosition) error {
	if h.failNext[id] {
		h.failNext[id] = false
		return model.ErrSwitchFailed
	}
	return nil
}

type hardwareAck struct{}

func (hardwareAck) Ack(id model.SignalID, aspect model.SignalAspect) error {
	return nil
}

type Application struct {
	cfg       Config
	httpSrv   *http.Server
	track     *track.Service
	overlaps  *overlap.Registry
	switches  *sw.Machine
	signals   *signal.Service
	interlock *interlock.Service
	planner   *route.Planner
	journal   *record.Journal
	dedup     *dedup.Table
	store     *track.OccupancyStore
}

func BuildApplication(cfg Config) (*Application, error) {
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		return nil, err
	}
	sections := []model.SectionID{"T1", "T2", "T3", "T4", "T5", "T6"}
	store := track.NewOccupancyStore()
	trk := track.NewService(sections, store)
	overlaps := overlap.NewRegistry([]overlap.Definition{
		{ID: "OV1", Sections: []model.SectionID{"T6"}},
	})
	confirmer := newHardwareConfirmer()
	switches := sw.NewMachine(sw.Config{
		ThrowDelay:     cfg.ThrowDelay,
		ConfirmTimeout: cfg.ConfirmTimeout,
		PollInterval:   cfg.PollInterval,
	}, confirmer)
	signals := signal.NewService(signal.Config{AckTimeout: cfg.AckTimeout}, hardwareAck{}.Ack)
	for _, id := range []model.SignalID{"S1", "S2", "S3"} {
		signals.Register(id)
	}
	ic := interlock.NewService(interlock.Options{
		Track:    trk,
		Overlaps: overlaps,
		Switches: switches,
		Signals:  signals,
	})
	journal := record.NewJournal(cfg.DataDir)
	dedupTable := dedup.NewTable()
	planner := route.NewPlanner(route.Options{
		Interlock:      ic,
		Switches:       switches,
		Journal:        journal,
		Dedup:          dedupTable,
		CancelSink:     store,
		SettingTimeout: cfg.SettingTimeout,
	})
	app := &Application{
		cfg:       cfg,
		track:     trk,
		overlaps:  overlaps,
		switches:  switches,
		signals:   signals,
		interlock: ic,
		planner:   planner,
		journal:   journal,
		dedup:     dedupTable,
		store:     store,
	}
	if err := app.LoadYard(); err != nil {
		return nil, err
	}
	app.registerRoutes()
	return app, nil
}

func (a *Application) registerRoutes() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", a.handleConsole)
	mux.HandleFunc("GET /healthz", a.handleHealth)
	mux.HandleFunc("POST /api/v1/routes", a.handleSetRoute)
	mux.HandleFunc("POST /api/v1/routes/{id}/cancel", a.handleCancelRoute)
	mux.HandleFunc("GET /api/v1/routes", a.handleListRoutes)
	mux.HandleFunc("GET /api/v1/sections", a.handleListSections)
	mux.HandleFunc("GET /api/v1/signals", a.handleListSignals)
	mux.HandleFunc("POST /api/v1/signals/upgrade", a.handleUpgradeSignal)
	mux.HandleFunc("POST /api/v1/emergency", a.handleEmergency)
	mux.HandleFunc("POST /api/v1/trains/occupy", a.handleOccupy)
	mux.HandleFunc("POST /api/v1/trains/clear", a.handleClear)
	mux.HandleFunc("POST /api/v1/recovery", a.handleRecovery)
	a.httpSrv = &http.Server{
		Addr:              a.cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
}

func (a *Application) Serve() error {
	if a.httpSrv == nil {
		a.registerRoutes()
	}
	err := a.httpSrv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (a *Application) Shutdown(ctx context.Context) error {
	if a.httpSrv == nil {
		return nil
	}
	return a.httpSrv.Shutdown(ctx)
}

func (a *Application) RunBackground(ctx context.Context) {
	refresh := a.cfg.RefreshEvery
	if refresh <= 0 {
		refresh = 30 * time.Second
	}
	rotate := a.cfg.RotateEvery
	if rotate <= 0 {
		rotate = 6 * time.Hour
	}
	refreshTicker := time.NewTicker(refresh)
	rotateTicker := time.NewTicker(rotate)
	defer refreshTicker.Stop()
	defer rotateTicker.Stop()
	for {
		select {
		case <-ctx.Done():
			_ = a.journal.Close()
			return
		case <-refreshTicker.C:
			_ = a.interlock.RefreshOccupancy()
		case <-rotateTicker.C:
			_ = a.journal.Rotate()
		}
	}
}
