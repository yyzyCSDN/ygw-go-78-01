package main

import (
	"railx/internal/interlock"
	"railx/internal/model"
)

type yardPlan struct {
	ID        model.RouteID
	Signal    model.SignalID
	Overlap   model.OverlapID
	Sections  []model.SectionID
	Switches  []model.SwitchRequirement
	Direction string
	Priority  int
	Approach  bool
}

func yardPlans() []yardPlan {
	return []yardPlan{
		{
			ID:        "R1",
			Signal:    "S1",
			Overlap:   "OV1",
			Sections:  []model.SectionID{"T1", "T2", "T3"},
			Switches:  []model.SwitchRequirement{{ID: "W1", Position: model.SwitchNormal}},
			Direction: "up",
			Priority:  1,
			Approach:  true,
		},
		{
			ID:        "R2",
			Signal:    "S2",
			Overlap:   "",
			Sections:  []model.SectionID{"T3", "T4"},
			Switches:  []model.SwitchRequirement{{ID: "W2", Position: model.SwitchReverse}},
			Direction: "down",
			Priority:  2,
		},
		{
			ID:        "R3",
			Signal:    "S3",
			Overlap:   "OV1",
			Sections:  []model.SectionID{"T5", "T6"},
			Switches:  []model.SwitchRequirement{{ID: "W1", Position: model.SwitchReverse}},
			Direction: "up",
			Priority:  1,
		},
	}
}

func yardToPlan(yp yardPlan) model.RoutePlan {
	return model.RoutePlan{
		ID:        yp.ID,
		Signal:    yp.Signal,
		Overlap:   yp.Overlap,
		Sections:  append([]model.SectionID(nil), yp.Sections...),
		Switches:  append([]model.SwitchRequirement(nil), yp.Switches...),
		Direction: yp.Direction,
		Priority:  yp.Priority,
		Approach:  yp.Approach,
	}
}

func findYard(id model.RouteID) yardPlan {
	for _, yp := range yardPlans() {
		if yp.ID == id {
			return yp
		}
	}
	return yardPlan{ID: id}
}

func initialConflictRules() []interlock.ConflictRule {
	return []interlock.ConflictRule{
		{RouteA: "R1", RouteB: "R3"},
	}
}
