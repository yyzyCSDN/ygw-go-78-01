package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"railx/internal/model"
)

func (a *Application) handleConsole(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/console.html")
}

func (a *Application) handleHealth(w http.ResponseWriter, r *http.Request) {
	summary := a.interlock.SectionSummary()
	events, _ := a.journal.Count()
	conflicts := a.interlock.ConflictTable().Snapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"routes":         len(a.planner.ActiveIDs()),
		"open_handles":   a.journal.HandleCount(),
		"sections":       a.track.SectionCount(),
		"clear_sections": summary["clear"],
		"events":         events,
		"journal_seq":    a.journal.Seq(),
		"dedup_entries":  a.dedup.Count(),
		"cancel_writes":  a.store.WriteCount(),
		"conflict_rules": len(conflicts),
		"all_closed":     a.interlock.AllClosed(),
	})
}

func (a *Application) handleSetRoute(w http.ResponseWriter, r *http.Request) {
	var req setRouteRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	plan := req.plan()
	if req.Yard != "" {
		plan = yardToPlan(findYard(model.RouteID(req.Yard)))
	}
	if err := a.planner.SetRoute(plan); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": plan.ID, "state": model.RouteLocked.String()})
}

func (a *Application) handleCancelRoute(w http.ResponseWriter, r *http.Request) {
	id := model.RouteID(r.PathValue("id"))
	if err := a.planner.Cancel(id); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "state": model.RouteIdle.String()})
}

func (a *Application) handleListRoutes(w http.ResponseWriter, r *http.Request) {
	type row struct {
		ID    string `json:"id"`
		State string `json:"state"`
	}
	rows := make([]row, 0)
	for _, id := range a.planner.ActiveIDs() {
		rows = append(rows, row{ID: string(id), State: a.planner.State(id).String()})
	}
	writeJSON(w, http.StatusOK, rows)
}

func (a *Application) handleListSections(w http.ResponseWriter, r *http.Request) {
	type row struct {
		ID      string `json:"id"`
		State   string `json:"state"`
		TrainID string `json:"train_id"`
		Locked  bool   `json:"locked"`
	}
	rows := make([]row, 0)
	for _, id := range []model.SectionID{"T1", "T2", "T3", "T4", "T5", "T6"} {
		rec, err := a.track.Status(id)
		if err != nil {
			continue
		}
		rows = append(rows, row{ID: string(id), State: rec.State.String(), TrainID: rec.TrainID, Locked: rec.Locked})
	}
	writeJSON(w, http.StatusOK, rows)
}

func (a *Application) handleListSignals(w http.ResponseWriter, r *http.Request) {
	type row struct {
		ID     string `json:"id"`
		Aspect string `json:"aspect"`
	}
	rows := make([]row, 0)
	for _, id := range a.signals.IDs() {
		rec := a.signals.Record(id)
		if rec == nil {
			continue
		}
		rows = append(rows, row{ID: string(id), Aspect: rec.Aspect.String()})
	}
	writeJSON(w, http.StatusOK, rows)
}

func (a *Application) handleUpgradeSignal(w http.ResponseWriter, r *http.Request) {
	var req upgradeRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := a.interlock.UpgradeSignal(model.SignalID(req.ID), req.aspect(), req.conflictRules()); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": req.ID, "aspect": req.Aspect})
}

func (a *Application) handleEmergency(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := a.interlock.EmergencyShutdown(ctx); err != nil {
		writeError(w, http.StatusGatewayTimeout, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"all_closed": true})
}

func (a *Application) handleOccupy(w http.ResponseWriter, r *http.Request) {
	var req occupyRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := a.track.Table().SetOccupied(model.SectionID(req.Section), req.TrainID, req.Seq); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	if req.Route != "" {
		if err := a.planner.OnTrainEnter(model.RouteID(req.Route)); err != nil {
			writeError(w, http.StatusConflict, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"section": req.Section, "state": model.SectionOccupied.String()})
}

func (a *Application) handleRecovery(w http.ResponseWriter, r *http.Request) {
	if err := a.track.Rebase(nil); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err := a.planner.Rebuild(a.track); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"recovered": true})
}

func (a *Application) handleClear(w http.ResponseWriter, r *http.Request) {
	var req clearRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := a.track.Table().SetClear(model.SectionID(req.Section), req.Seq); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"section": req.Section, "state": model.SectionClear.String()})
}

func readJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
