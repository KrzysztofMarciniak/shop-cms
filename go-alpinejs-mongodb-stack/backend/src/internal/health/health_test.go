package health_test

import (
	"backend/src/internal/health"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	health.HealthHandler(w, req)
	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	var data map[string]string
	err := json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if data["status"] != "ok" {
		t.Errorf("expected status 'ok', got '%s'", data["status"])
	}
}
