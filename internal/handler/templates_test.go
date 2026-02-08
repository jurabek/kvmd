package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListTemplates(t *testing.T) {
	mux := http.NewServeMux()
	AddTemplatesRoute(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/templates", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected content-type application/json, got %s", contentType)
	}

	var result []map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(result) != 7 {
		t.Fatalf("expected 7 templates, got %d", len(result))
	}

	// Check Ubuntu template
	ubuntu := result[0]
	if ubuntu["id"] != "ubuntu-24.04" {
		t.Errorf("expected id ubuntu-24.04, got %v", ubuntu["id"])
	}
	if ubuntu["name"] != "Ubuntu 24.04 LTS" {
		t.Errorf("expected name 'Ubuntu 24.04 LTS', got %v", ubuntu["name"])
	}
	if ubuntu["cpu_count"] != float64(2) {
		t.Errorf("expected cpu_count 2, got %v", ubuntu["cpu_count"])
	}

	// Check Windows 11 template
	var win11 map[string]any
	for _, tmpl := range result {
		if tmpl["id"] == "windows-11" {
			win11 = tmpl
			break
		}
	}
	if win11 == nil {
		t.Fatal("windows-11 template not found")
	}
	if win11["disk_size_gb"] != float64(64) {
		t.Errorf("expected disk_size_gb 64, got %v", win11["disk_size_gb"])
	}
}
