package model

const (
	EventRouteSet       = "route_set"
	EventRouteOccupied  = "route_occupied"
	EventRouteCancel    = "route_cancel"
	EventRouteUnlock    = "route_unlock"
	EventRouteRecovered = "route_recovered"
	EventDedup          = "dedup"
)

func ValidatePlan(plan RoutePlan) error {
	if plan.ID == "" {
		return ErrRouteNotFound
	}
	if plan.Signal == "" {
		return ErrInvalidPlan
	}
	if len(plan.Sections) == 0 {
		return ErrInvalidPlan
	}
	for _, req := range plan.Switches {
		if req.ID == "" {
			return ErrInvalidPlan
		}
	}
	return nil
}

func PlanKey(plan RoutePlan) string {
	key := string(plan.ID)
	for _, sec := range plan.Sections {
		key += ":" + string(sec)
	}
	for _, req := range plan.Switches {
		key += ":" + string(req.ID) + req.Position.String()
	}
	return key
}
