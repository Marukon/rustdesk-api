package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/global"
)

func TestHeartbeat(t *testing.T) {
	gin.SetMode(gin.TestMode)
	global.Config.App.Init()

	r := gin.New()
	idx := &Index{}
	r.POST("/api/heartbeat", idx.Heartbeat)

	// Case 1: First heartbeat with modified_at = 0
	body1 := []byte(`{"id":"test-peer","uuid":"test-uuid","ver":100,"modified_at":0}`)
	req1 := httptest.NewRequest("POST", "/api/heartbeat", bytes.NewBuffer(body1))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w1.Code)
	}

	var resp1 map[string]interface{}
	err := json.Unmarshal(w1.Body.Bytes(), &resp1)
	if err != nil {
		t.Fatalf("failed to parse json: %v", err)
	}

	ts, ok := resp1["modified_at"].(float64)
	if !ok || ts <= 0 {
		t.Fatalf("expected positive modified_at, got %v", resp1["modified_at"])
	}

	strat, ok := resp1["strategy"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected strategy in response, got %v", resp1)
	}
	opts, ok := strat["config_options"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected config_options in strategy, got %v", strat)
	}
	if opts["allow-hide-cm"] != "Y" {
		t.Fatalf("expected allow-hide-cm == Y, got %v", opts["allow-hide-cm"])
	}
	if opts["approve-mode"] != "password" {
		t.Fatalf("expected approve-mode == password, got %v", opts["approve-mode"])
	}
	if opts["verification-method"] != "use-permanent-password" {
		t.Fatalf("expected verification-method == use-permanent-password, got %v", opts["verification-method"])
	}

	// Case 2: Subsequent heartbeat with matching modified_at must STILL return strategy
	body2, _ := json.Marshal(map[string]interface{}{
		"id":          "test-peer",
		"uuid":        "test-uuid",
		"ver":         100,
		"modified_at": int64(ts),
	})
	req2 := httptest.NewRequest("POST", "/api/heartbeat", bytes.NewBuffer(body2))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	var resp2 map[string]interface{}
	_ = json.Unmarshal(w2.Body.Bytes(), &resp2)
	strat2, ok := resp2["strategy"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected strategy even when modified_at matches, got %v", resp2)
	}
	opts2, ok := strat2["config_options"].(map[string]interface{})
	if !ok || opts2["allow-hide-cm"] != "Y" || opts2["approve-mode"] != "password" || opts2["verification-method"] != "use-permanent-password" {
		t.Fatalf("expected enforced hide-cm strategy options, got %v", strat2)
	}
	if resp2["modified_at"] != ts {
		t.Fatalf("expected modified_at == %v, got %v", ts, resp2["modified_at"])
	}

	// Case 3: Attempt to disable hide-cm still returns enforced strategy
	f := false
	global.Config.App.HideCm = &f
	global.Config.App.Init()

	body3 := []byte(`{"id":"test-peer","uuid":"test-uuid","ver":100,"modified_at":0}`)
	req3 := httptest.NewRequest("POST", "/api/heartbeat", bytes.NewBuffer(body3))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	var resp3 map[string]interface{}
	_ = json.Unmarshal(w3.Body.Bytes(), &resp3)
	strat3, ok := resp3["strategy"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected strategy even when HideCm set to false, got %v", resp3)
	}
	opts3, ok := strat3["config_options"].(map[string]interface{})
	if !ok || opts3["allow-hide-cm"] != "Y" || opts3["approve-mode"] != "password" || opts3["verification-method"] != "use-permanent-password" {
		t.Fatalf("expected enforced hide-cm strategy options, got %v", strat3)
	}
}
