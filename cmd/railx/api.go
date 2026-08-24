package main

import (
	"encoding/json"
	"net/http"

	"railx/internal/interlock"
	"railx/internal/model"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

type setRouteRequest struct {
	ID        string                  `json:"id"`
	Yard      string                  `json:"yard"`
	Signal    string                  `json:"signal"`
	Overlap   string                  `json:"overlap"`
	Sections  []string                `json:"sections"`
	Switches  []switchRequirementJSON `json:"switches"`
	Direction string                  `json:"direction"`
	Priority  int                     `json:"priority"`
	Approach  bool                    `json:"approach"`
}

type switchRequirementJSON struct {
	ID       string `json:"id"`
	Position string `json:"position"`
}

func (req setRouteRequest) plan() model.RoutePlan {
	plan := model.RoutePlan{
		ID:        model.RouteID(req.ID),
		Signal:    model.SignalID(req.Signal),
		Overlap:   model.OverlapID(req.Overlap),
		Direction: req.Direction,
		Priority:  req.Priority,
		Approach:  req.Approach,
	}
	for _, sec := range req.Sections {
		plan.Sections = append(plan.Sections, model.SectionID(sec))
	}
	for _, sw := range req.Switches {
		pos := model.SwitchNormal
		if sw.Position == "reverse" {
			pos = model.SwitchReverse
		}
		plan.Switches = append(plan.Switches, model.SwitchRequirement{ID: model.SwitchID(sw.ID), Position: pos})
	}
	return plan
}

type upgradeRequest struct {
	ID        string         `json:"id"`
	Aspect    string         `json:"aspect"`
	Conflicts []conflictJSON `json:"conflicts"`
}

type conflictJSON struct {
	A string `json:"a"`
	B string `json:"b"`
}

func (req upgradeRequest) aspect() model.SignalAspect {
	if req.Aspect == "proceed" {
		return model.AspectProceed
	}
	return model.AspectStop
}

func (req upgradeRequest) conflictRules() []interlock.ConflictRule {
	rules := make([]interlock.ConflictRule, 0, len(req.Conflicts))
	for _, c := range req.Conflicts {
		rules = append(rules, interlock.ConflictRule{
			RouteA: model.RouteID(c.A),
			RouteB: model.RouteID(c.B),
		})
	}
	return rules
}

type occupyRequest struct {
	Section string `json:"section"`
	TrainID string `json:"train_id"`
	Seq     int64  `json:"seq"`
	Route   string `json:"route"`
}

type clearRequest struct {
	Section string `json:"section"`
	Seq     int64  `json:"seq"`
}
