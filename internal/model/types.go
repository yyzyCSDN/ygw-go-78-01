package model

import "time"

type RouteID string

type SectionID string

type SwitchID string

type SignalID string

type OverlapID string

type RouteState int

const (
	RouteIdle RouteState = iota
	RouteSetting
	RouteLocked
	RouteOccupied
	RouteClearing
)

type SwitchPosition int

const (
	SwitchNormal SwitchPosition = iota
	SwitchReverse
)

type SwitchState int

const (
	SwitchIdle SwitchState = iota
	SwitchMoving
	SwitchReverseHeld
	SwitchLocked
)

type SectionState int

const (
	SectionClear SectionState = iota
	SectionOccupied
	SectionLocked
)

type SignalAspect int

const (
	AspectStop SignalAspect = iota
	AspectProceed
)

type SwitchRequirement struct {
	ID       SwitchID
	Position SwitchPosition
}

type RoutePlan struct {
	ID        RouteID
	Signal    SignalID
	Overlap   OverlapID
	Sections  []SectionID
	Switches  []SwitchRequirement
	Direction string
	Priority  int
	Approach  bool
}

type Event struct {
	Seq    int64
	At     time.Time
	Kind   string
	Route  RouteID
	Detail string
	Hash   uint64
}
