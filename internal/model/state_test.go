package model

import "testing"

func TestRouteTransitions(t *testing.T) {
	if !CanTransitionRoute(RouteIdle, RouteSetting) {
		t.Fatal("idle must move to setting")
	}
	if !CanTransitionRoute(RouteLocked, RouteClearing) {
		t.Fatal("locked must move to clearing")
	}
	if CanTransitionRoute(RouteIdle, RouteOccupied) {
		t.Fatal("idle cannot jump to occupied")
	}
	if RouteSetting.String() != "setting" {
		t.Fatal("unexpected route state name")
	}
}

func TestSectionTransitions(t *testing.T) {
	if !CanTransitionSection(SectionClear, SectionOccupied) {
		t.Fatal("clear must move to occupied")
	}
	if !CanTransitionSection(SectionOccupied, SectionClear) {
		t.Fatal("occupied must move back to clear")
	}
	if !CanTransitionSection(SectionLocked, SectionOccupied) {
		t.Fatal("locked section can be occupied by the route train")
	}
	if !CanTransitionSection(SectionClear, SectionLocked) {
		t.Fatal("clear must move to locked")
	}
}

func TestSwitchTransitions(t *testing.T) {
	if !CanTransitionSwitch(SwitchIdle, SwitchMoving) {
		t.Fatal("idle must move to moving")
	}
	if !CanTransitionSwitch(SwitchIdle, SwitchLocked) {
		t.Fatal("idle switch in required position can lock directly")
	}
	if !CanTransitionSwitch(SwitchLocked, SwitchIdle) {
		t.Fatal("locked must move back to idle")
	}
	if CanTransitionSwitch(SwitchMoving, SwitchLocked) {
		t.Fatal("moving switch cannot lock")
	}
}

func TestSignalAspectString(t *testing.T) {
	if AspectProceed.String() != "proceed" {
		t.Fatal("unexpected aspect name")
	}
	if AspectStop.String() != "stop" {
		t.Fatal("unexpected aspect name")
	}
}
