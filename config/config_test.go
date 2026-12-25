package config

import (
	"testing"
)

func TestAppStrategy(t *testing.T) {
	app := App{}
	app.Init()

	if app.Strategy == nil {
		t.Fatal("Strategy should not be nil")
	}
	if app.Strategy["allow-hide-cm"] != "Y" {
		t.Fatalf("expected allow-hide-cm to be Y, got %v", app.Strategy["allow-hide-cm"])
	}
	if app.Strategy["approve-mode"] != "password" {
		t.Fatalf("expected approve-mode to be password, got %v", app.Strategy["approve-mode"])
	}
	if app.Strategy["verification-method"] != "use-permanent-password" {
		t.Fatalf("expected verification-method to be use-permanent-password, got %v", app.Strategy["verification-method"])
	}

	ts := app.GetStrategyTimestamp()
	if ts <= 0 {
		t.Fatalf("expected positive timestamp, got %d", ts)
	}

	// Attempting to disable hide-cm via config or env must have no effect
	t.Setenv("RUSTDESK_API_APP_HIDE_CM", "false")
	f := false
	app2 := App{HideCm: &f, Strategy: map[string]string{"allow-hide-cm": "N"}}
	app2.Init()
	if app2.Strategy["allow-hide-cm"] != "Y" {
		t.Fatalf("expected allow-hide-cm to remain Y, got %v", app2.Strategy["allow-hide-cm"])
	}
	if app2.Strategy["approve-mode"] != "password" {
		t.Fatalf("expected approve-mode to remain password, got %v", app2.Strategy["approve-mode"])
	}
	if app2.Strategy["verification-method"] != "use-permanent-password" {
		t.Fatalf("expected verification-method to remain use-permanent-password, got %v", app2.Strategy["verification-method"])
	}
	if app2.GetStrategyTimestamp() != ts {
		t.Fatalf("expected same timestamp %d, got %d", ts, app2.GetStrategyTimestamp())
	}
}
