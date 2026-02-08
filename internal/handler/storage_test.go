package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jurabek/kvmd/internal/service"
)

type mockStorageService struct {
	listPools  func(ctx context.Context) ([]service.StoragePoolUsage, error)
	createPool func(ctx context.Context, req service.CreatePoolRequest) (*service.StoragePoolUsage, error)
}

func (m *mockStorageService) ListPools(ctx context.Context) ([]service.StoragePoolUsage, error) {
	return m.listPools(ctx)
}

func (m *mockStorageService) CreatePool(ctx context.Context, req service.CreatePoolRequest) (*service.StoragePoolUsage, error) {
	return m.createPool(ctx, req)
}

func TestListPools_handler_success(t *testing.T) {
	t.Parallel()
	mock := &mockStorageService{
		listPools: func(ctx context.Context) ([]service.StoragePoolUsage, error) {
			return []service.StoragePoolUsage{
				{Name: "default", State: 2, Capacity: 107374182400, Allocation: 21474836480, Available: 85899345920},
			}, nil
		},
	}

	mux := http.NewServeMux()
	AddStorageRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/storage/pools", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}

	var pools []service.StoragePoolUsage
	if err := json.NewDecoder(rec.Body).Decode(&pools); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(pools) != 1 {
		t.Fatalf("expected 1 pool, got %d", len(pools))
	}
	if pools[0].Name != "default" {
		t.Errorf("expected pool name default, got %q", pools[0].Name)
	}
}

func TestListPools_handler_error(t *testing.T) {
	t.Parallel()
	mock := &mockStorageService{
		listPools: func(ctx context.Context) ([]service.StoragePoolUsage, error) {
			return nil, errors.New("libvirt down")
		},
	}

	mux := http.NewServeMux()
	AddStorageRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/storage/pools", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestCreatePool_handler_success(t *testing.T) {
	t.Parallel()
	mock := &mockStorageService{
		createPool: func(ctx context.Context, req service.CreatePoolRequest) (*service.StoragePoolUsage, error) {
			return &service.StoragePoolUsage{
				Name:       req.Name,
				State:      2,
				Capacity:   107374182400,
				Allocation: 0,
				Available:  107374182400,
			}, nil
		},
	}

	mux := http.NewServeMux()
	AddStorageRoute(mux, mock)

	body := `{"name":"new-pool","path":"/var/lib/kvmd/new-pool"}`
	req := httptest.NewRequest(http.MethodPost, "/api/storage/pools", strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	var pool service.StoragePoolUsage
	if err := json.NewDecoder(rec.Body).Decode(&pool); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if pool.Name != "new-pool" {
		t.Errorf("expected pool name new-pool, got %q", pool.Name)
	}
}

func TestCreatePool_handler_conflict(t *testing.T) {
	t.Parallel()
	mock := &mockStorageService{
		createPool: func(ctx context.Context, req service.CreatePoolRequest) (*service.StoragePoolUsage, error) {
			return nil, service.ErrPoolExists
		},
	}

	mux := http.NewServeMux()
	AddStorageRoute(mux, mock)

	body := `{"name":"default","path":"/var/lib/kvmd/images"}`
	req := httptest.NewRequest(http.MethodPost, "/api/storage/pools", strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Errorf("expected status %d, got %d", http.StatusConflict, rec.Code)
	}
}

func TestCreatePool_handler_invalidBody(t *testing.T) {
	t.Parallel()
	mock := &mockStorageService{}

	mux := http.NewServeMux()
	AddStorageRoute(mux, mock)

	req := httptest.NewRequest(http.MethodPost, "/api/storage/pools", strings.NewReader("not json"))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreatePool_handler_validation(t *testing.T) {
	t.Parallel()
	mock := &mockStorageService{}

	mux := http.NewServeMux()
	AddStorageRoute(mux, mock)

	body := `{"name":"","path":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/storage/pools", strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	var resp map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["error"] != "validation failed" {
		t.Errorf("expected validation failed error, got %q", resp["error"])
	}
	fields, ok := resp["fields"].(map[string]any)
	if !ok {
		t.Fatal("expected fields in response")
	}
	if _, ok := fields["name"]; !ok {
		t.Error("expected name field error")
	}
	if _, ok := fields["path"]; !ok {
		t.Error("expected path field error")
	}
}

func TestCreatePool_handler_serviceError(t *testing.T) {
	t.Parallel()
	mock := &mockStorageService{
		createPool: func(ctx context.Context, req service.CreatePoolRequest) (*service.StoragePoolUsage, error) {
			return nil, errors.New("internal failure")
		},
	}

	mux := http.NewServeMux()
	AddStorageRoute(mux, mock)

	body := `{"name":"new-pool","path":"/var/lib/kvmd/new-pool"}`
	req := httptest.NewRequest(http.MethodPost, "/api/storage/pools", strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
