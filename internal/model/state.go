package model

var routeTransitions = map[RouteState][]RouteState{
	RouteIdle:     {RouteSetting},
	RouteSetting:  {RouteLocked, RouteIdle},
	RouteLocked:   {RouteOccupied, RouteClearing, RouteIdle},
	RouteOccupied: {RouteClearing},
	RouteClearing: {RouteIdle},
}

var switchTransitions = map[SwitchState][]SwitchState{
	SwitchIdle:        {SwitchMoving, SwitchLocked, SwitchReverseHeld},
	SwitchMoving:      {SwitchReverseHeld, SwitchIdle},
	SwitchReverseHeld: {SwitchLocked, SwitchIdle},
	SwitchLocked:      {SwitchIdle},
}

var sectionTransitions = map[SectionState][]SectionState{
	SectionClear:    {SectionOccupied, SectionLocked},
	SectionOccupied: {SectionClear},
	SectionLocked:   {SectionOccupied, SectionClear},
}

func CanTransitionRoute(from, to RouteState) bool {
	for _, next := range routeTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

func CanTransitionSwitch(from, to SwitchState) bool {
	for _, next := range switchTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

func CanTransitionSection(from, to SectionState) bool {
	for _, next := range sectionTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

func (s RouteState) String() string {
	switch s {
	case RouteIdle:
		return "idle"
	case RouteSetting:
		return "setting"
	case RouteLocked:
		return "locked"
	case RouteOccupied:
		return "occupied"
	case RouteClearing:
		return "clearing"
	}
	return "unknown"
}

func (s SwitchState) String() string {
	switch s {
	case SwitchIdle:
		return "idle"
	case SwitchMoving:
		return "moving"
	case SwitchReverseHeld:
		return "reverse"
	case SwitchLocked:
		return "locked"
	}
	return "unknown"
}

func (s SectionState) String() string {
	switch s {
	case SectionClear:
		return "clear"
	case SectionOccupied:
		return "occupied"
	case SectionLocked:
		return "locked"
	}
	return "unknown"
}

func (p SwitchPosition) String() string {
	if p == SwitchReverse {
		return "reverse"
	}
	return "normal"
}

func (a SignalAspect) String() string {
	if a == AspectProceed {
		return "proceed"
	}
	return "stop"
}
