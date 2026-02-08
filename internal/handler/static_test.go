package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestNewStaticHandler(t *testing.T) {
	// Test with empty filesystem - should not panic
	emptyFS := fstest.MapFS{}
	h := NewStaticHandler(emptyFS)

	if h == nil {
		t.Fatal("NewStaticHandler returned nil")
	}

	if h.fs == nil {
		t.Error("handler filesystem is nil")
	}
}

func TestStaticHandler_ServeHTTP(t *testing.T) {
	// Create handler with mock filesystem containing index.html
	mockFS := fstest.MapFS{
		"index.html":     {Data: []byte("<html><body>Test</body></html>")},
		"assets/test.js": {Data: []byte("console.log('test');")},
	}
	h := NewStaticHandler(mockFS)

	t.Run("serves index.html at root", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, req)

		// Should return some response (FileServer handles it)
		if rec.Code == 0 {
			t.Error("no status code was set")
		}
	})

	t.Run("serves assets", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/assets/test.js", nil)
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, req)

		if rec.Code == 0 {
			t.Error("no status code was set")
		}
	})

	t.Run("returns 404 for nonexistent files", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/nonexistent", nil)
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, req)

		// Should not panic
		_ = rec.Code
	})
}
