package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthCheck(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	resRecord := httptest.NewRecorder()

	HealthCheck(resRecord, req)

	if resRecord.Code != http.StatusOK {
		t.Errorf("expected status %d got %d", http.StatusOK, resRecord.Code)
	}

	if resRecord.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected Content-Type application/json got %s", resRecord.Header().Get("Content-Type"))
	}

	var status Status

	err := json.Unmarshal(resRecord.Body.Bytes(), &status)
	if err != nil {
		t.Fatalf("failed to decode response %v", err)
	}

	if status.Status != "ok" {
		t.Fatalf("expected status %s got %v", "ok", status.Status)
	}
}
