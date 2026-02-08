package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jurabek/kvmd/internal/service"
)

type mockISOService struct {
	listISOs  func(ctx context.Context) ([]service.ISOInfo, error)
	uploadISO func(ctx context.Context, filename string, r io.Reader) (*service.ISOInfo, error)
}

func (m *mockISOService) ListISOs(ctx context.Context) ([]service.ISOInfo, error) {
	return m.listISOs(ctx)
}

func (m *mockISOService) UploadISO(ctx context.Context, filename string, r io.Reader) (*service.ISOInfo, error) {
	return m.uploadISO(ctx, filename, r)
}

func TestListISOs_handler_success(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 2, 8, 12, 0, 0, 0, time.UTC)
	mock := &mockISOService{
		listISOs: func(ctx context.Context) ([]service.ISOInfo, error) {
			return []service.ISOInfo{
				{Name: "ubuntu-24.04.iso", Size: 4700000000, Modified: now},
			}, nil
		},
	}

	mux := http.NewServeMux()
	AddISORoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/storage/isos", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}

	var isos []service.ISOInfo
	if err := json.NewDecoder(rec.Body).Decode(&isos); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(isos) != 1 {
		t.Fatalf("expected 1 ISO, got %d", len(isos))
	}
	if isos[0].Name != "ubuntu-24.04.iso" {
		t.Errorf("expected ubuntu-24.04.iso, got %q", isos[0].Name)
	}
}

func TestListISOs_handler_empty(t *testing.T) {
	t.Parallel()
	mock := &mockISOService{
		listISOs: func(ctx context.Context) ([]service.ISOInfo, error) {
			return []service.ISOInfo{}, nil
		},
	}

	mux := http.NewServeMux()
	AddISORoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/storage/isos", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestListISOs_handler_error(t *testing.T) {
	t.Parallel()
	mock := &mockISOService{
		listISOs: func(ctx context.Context) ([]service.ISOInfo, error) {
			return nil, errors.New("read dir failed")
		},
	}

	mux := http.NewServeMux()
	AddISORoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/storage/isos", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestUploadISO_handler_success(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 2, 8, 12, 0, 0, 0, time.UTC)
	mock := &mockISOService{
		uploadISO: func(ctx context.Context, filename string, r io.Reader) (*service.ISOInfo, error) {
			return &service.ISOInfo{
				Name:     filename,
				Size:     1024,
				Modified: now,
			}, nil
		},
	}

	mux := http.NewServeMux()
	AddISORoute(mux, mock)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "test.iso")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("fake iso content")); err != nil {
		t.Fatal(err)
	}
	writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/storage/isos/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	var info service.ISOInfo
	if err := json.NewDecoder(rec.Body).Decode(&info); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if info.Name != "test.iso" {
		t.Errorf("expected name test.iso, got %q", info.Name)
	}
}

func TestUploadISO_handler_noFile(t *testing.T) {
	t.Parallel()
	mock := &mockISOService{}

	mux := http.NewServeMux()
	AddISORoute(mux, mock)

	req := httptest.NewRequest(http.MethodPost, "/api/storage/isos/upload", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestUploadISO_handler_invalidExtension(t *testing.T) {
	t.Parallel()
	mock := &mockISOService{
		uploadISO: func(ctx context.Context, filename string, r io.Reader) (*service.ISOInfo, error) {
			return nil, service.ErrInvalidISOExtension
		},
	}

	mux := http.NewServeMux()
	AddISORoute(mux, mock)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "test.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("not an iso")); err != nil {
		t.Fatal(err)
	}
	writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/storage/isos/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestUploadISO_handler_serviceError(t *testing.T) {
	t.Parallel()
	mock := &mockISOService{
		uploadISO: func(ctx context.Context, filename string, r io.Reader) (*service.ISOInfo, error) {
			return nil, errors.New("disk full")
		},
	}

	mux := http.NewServeMux()
	AddISORoute(mux, mock)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "test.iso")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("fake iso content")); err != nil {
		t.Fatal(err)
	}
	writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/storage/isos/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
