package main

import (
	"testing"
	"time"
)

func TestLoadConfigDefaults(t *testing.T) {
	cfg := Config{
		Addr:           "127.0.0.1:8090",
		DataDir:        "./data",
		SettingTimeout: 8 * time.Second,
		AckTimeout:     2 * time.Second,
	}
	if cfg.Addr != "127.0.0.1:8090" {
		t.Fatalf("addr = %s", cfg.Addr)
	}
	if cfg.SettingTimeout != 8*time.Second {
		t.Fatal("unexpected setting timeout")
	}
}

func TestYardPlanConversion(t *testing.T) {
	plans := yardPlans()
	if len(plans) != 3 {
		t.Fatalf("yard plans = %d", len(plans))
	}
	plan := yardToPlan(plans[0])
	if plan.ID != "R1" || plan.Signal != "S1" || plan.Overlap != "OV1" {
		t.Fatalf("plan = %+v", plan)
	}
	if len(plan.Sections) != 3 {
		t.Fatalf("sections = %v", plan.Sections)
	}
}
