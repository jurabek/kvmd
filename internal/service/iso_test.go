package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

type mockFileInfo struct {
	name    string
	size    int64
	modTime time.Time
	isDir   bool
}

func (m mockFileInfo) Name() string       { return m.name }
func (m mockFileInfo) Size() int64        { return m.size }
func (m mockFileInfo) Mode() fs.FileMode  { return 0o644 }
func (m mockFileInfo) ModTime() time.Time { return m.modTime }
func (m mockFileInfo) IsDir() bool        { return m.isDir }
func (m mockFileInfo) Sys() any           { return nil }

type mockDirEntry struct {
	info mockFileInfo
}

func (m mockDirEntry) Name() string               { return m.info.name }
func (m mockDirEntry) IsDir() bool                { return m.info.isDir }
func (m mockDirEntry) Type() fs.FileMode          { return 0 }
func (m mockDirEntry) Info() (fs.FileInfo, error) { return m.info, nil }

type mockWriteCloser struct {
	buf bytes.Buffer
}

func (m *mockWriteCloser) Write(p []byte) (int, error) { return m.buf.Write(p) }
func (m *mockWriteCloser) Close() error                { return nil }

type mockISOFS struct {
	readDir    func(string) ([]fs.DirEntry, error)
	stat       func(string) (fs.FileInfo, error)
	createFile func(string) (io.WriteCloser, error)
}

func (m *mockISOFS) ReadDir(name string) ([]fs.DirEntry, error) {
	return m.readDir(name)
}

func (m *mockISOFS) Stat(name string) (fs.FileInfo, error) {
	return m.stat(name)
}

func (m *mockISOFS) CreateFile(name string) (io.WriteCloser, error) {
	return m.createFile(name)
}

func newDefaultISOFS() *mockISOFS {
	now := time.Date(2026, 2, 8, 12, 0, 0, 0, time.UTC)
	return &mockISOFS{
		readDir: func(name string) ([]fs.DirEntry, error) {
			return []fs.DirEntry{
				mockDirEntry{info: mockFileInfo{name: "ubuntu-24.04.iso", size: 4700000000, modTime: now}},
				mockDirEntry{info: mockFileInfo{name: "debian-12.iso", size: 3500000000, modTime: now}},
				mockDirEntry{info: mockFileInfo{name: "readme.txt", size: 100, modTime: now}},
				mockDirEntry{info: mockFileInfo{name: "subdir", isDir: true}},
			}, nil
		},
		stat: func(name string) (fs.FileInfo, error) {
			return mockFileInfo{name: "test.iso", size: 1024, modTime: now}, nil
		},
		createFile: func(name string) (io.WriteCloser, error) {
			return &mockWriteCloser{}, nil
		},
	}
}

func TestListISOs_success(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	svc := newISOServiceWithFS("/var/lib/kvmd/isos", mockFS)

	isos, err := svc.ListISOs(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(isos) != 2 {
		t.Fatalf("expected 2 ISOs, got %d", len(isos))
	}
	if isos[0].Name != "ubuntu-24.04.iso" {
		t.Errorf("expected ubuntu-24.04.iso, got %q", isos[0].Name)
	}
	if isos[0].Size != 4700000000 {
		t.Errorf("expected size 4700000000, got %d", isos[0].Size)
	}
	if isos[1].Name != "debian-12.iso" {
		t.Errorf("expected debian-12.iso, got %q", isos[1].Name)
	}
}

func TestListISOs_empty(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	mockFS.readDir = func(string) ([]fs.DirEntry, error) {
		return []fs.DirEntry{}, nil
	}
	svc := newISOServiceWithFS("/var/lib/kvmd/isos", mockFS)

	isos, err := svc.ListISOs(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(isos) != 0 {
		t.Errorf("expected 0 ISOs, got %d", len(isos))
	}
}

func TestListISOs_readDirError(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	mockFS.readDir = func(string) ([]fs.DirEntry, error) {
		return nil, errors.New("permission denied")
	}
	svc := newISOServiceWithFS("/var/lib/kvmd/isos", mockFS)

	_, err := svc.ListISOs(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestUploadISO_success(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	var createdPath string
	mockFS.createFile = func(name string) (io.WriteCloser, error) {
		createdPath = name
		return &mockWriteCloser{}, nil
	}
	svc := newISOServiceWithFS("/var/lib/kvmd/isos", mockFS)

	body := strings.NewReader("fake iso content")
	info, err := svc.UploadISO(context.Background(), "test.iso", body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Name != "test.iso" {
		t.Errorf("expected name test.iso, got %q", info.Name)
	}
	if createdPath != "/var/lib/kvmd/isos/test.iso" {
		t.Errorf("expected path /var/lib/kvmd/isos/test.iso, got %q", createdPath)
	}
}

func TestUploadISO_invalidExtension(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	svc := newISOServiceWithFS("/var/lib/kvmd/isos", mockFS)

	body := strings.NewReader("fake content")
	_, err := svc.UploadISO(context.Background(), "test.txt", body)
	if !errors.Is(err, ErrInvalidISOExtension) {
		t.Fatalf("expected ErrInvalidISOExtension, got %v", err)
	}
}

func TestUploadISO_createFileError(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	mockFS.createFile = func(name string) (io.WriteCloser, error) {
		return nil, errors.New("disk full")
	}
	svc := newISOServiceWithFS("/var/lib/kvmd/isos", mockFS)

	body := strings.NewReader("fake iso content")
	_, err := svc.UploadISO(context.Background(), "test.iso", body)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestUploadISO_writeError(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	mockFS.createFile = func(name string) (io.WriteCloser, error) {
		return &failingWriteCloser{}, nil
	}
	svc := newISOServiceWithFS("/var/lib/kvmd/isos", mockFS)

	body := strings.NewReader("fake iso content")
	_, err := svc.UploadISO(context.Background(), "test.iso", body)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestUploadISO_caseInsensitiveExtension(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	svc := newISOServiceWithFS("/var/lib/kvmd/isos", mockFS)

	body := strings.NewReader("fake iso content")
	info, err := svc.UploadISO(context.Background(), "Test.ISO", body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Name != "Test.ISO" {
		t.Errorf("expected name Test.ISO, got %q", info.Name)
	}
}

func TestUploadISO_pathTraversal(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	var createdPath string
	mockFS.createFile = func(name string) (io.WriteCloser, error) {
		createdPath = name
		return &mockWriteCloser{}, nil
	}
	svc := newISOServiceWithFS("/var/lib/kvmd/isos", mockFS)

	body := strings.NewReader("fake iso content")
	_, err := svc.UploadISO(context.Background(), "../../../etc/test.iso", body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if createdPath != "/var/lib/kvmd/isos/test.iso" {
		t.Errorf("expected sanitized path /var/lib/kvmd/isos/test.iso, got %q", createdPath)
	}
}

type failingWriteCloser struct{}

func (f *failingWriteCloser) Write(p []byte) (int, error) { return 0, errors.New("write failed") }
func (f *failingWriteCloser) Close() error                { return nil }

type mockHTTPDoer struct {
	doFunc func(req *http.Request) (*http.Response, error)
}

func (m *mockHTTPDoer) Do(req *http.Request) (*http.Response, error) {
	return m.doFunc(req)
}

type mockIDGen struct {
	id string
}

func (m mockIDGen) New() string { return m.id }

func newISOServiceForDownload(f isoFS, client httpDoer, idGen idGenerator) *ISOService {
	return &ISOService{
		isoDir:    "/var/lib/kvmd/isos",
		fs:        f,
		client:    client,
		idGen:     idGen,
		downloads: make(map[string]*DownloadProgress),
	}
}

func TestDownloadISO_success(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	var createdPath string
	mockFS.createFile = func(name string) (io.WriteCloser, error) {
		createdPath = name
		return &mockWriteCloser{}, nil
	}

	content := "fake iso data for download"
	client := &mockHTTPDoer{
		doFunc: func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Length": []string{fmt.Sprintf("%d", len(content))}},
				Body:       io.NopCloser(strings.NewReader(content)),
			}, nil
		},
	}

	svc := newISOServiceForDownload(mockFS, client, mockIDGen{id: "dl-123"})

	progress, err := svc.DownloadISO(context.Background(), "http://example.com/test.iso", "test.iso")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if progress.ID != "dl-123" {
		t.Errorf("expected id dl-123, got %q", progress.ID)
	}
	if progress.Filename != "test.iso" {
		t.Errorf("expected filename test.iso, got %q", progress.Filename)
	}

	// wait for async download to complete
	for i := 0; i < 100; i++ {
		p, err := svc.GetDownloadProgress(context.Background(), "dl-123")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.Done {
			if p.Error != "" {
				t.Fatalf("download errored: %s", p.Error)
			}
			if p.BytesDownloaded != int64(len(content)) {
				t.Errorf("expected %d bytes, got %d", len(content), p.BytesDownloaded)
			}
			if p.Percent != 100 {
				t.Errorf("expected 100%%, got %d%%", p.Percent)
			}
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	if createdPath != "/var/lib/kvmd/isos/test.iso" {
		t.Errorf("expected path /var/lib/kvmd/isos/test.iso, got %q", createdPath)
	}
}

func TestDownloadISO_invalidExtension(t *testing.T) {
	t.Parallel()
	svc := newISOServiceForDownload(newDefaultISOFS(), &mockHTTPDoer{}, mockIDGen{id: "x"})

	_, err := svc.DownloadISO(context.Background(), "http://example.com/file.txt", "file.txt")
	if !errors.Is(err, ErrInvalidISOExtension) {
		t.Fatalf("expected ErrInvalidISOExtension, got %v", err)
	}
}

func TestDownloadISO_httpError(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	client := &mockHTTPDoer{
		doFunc: func(req *http.Request) (*http.Response, error) {
			return nil, errors.New("connection refused")
		},
	}
	svc := newISOServiceForDownload(mockFS, client, mockIDGen{id: "dl-err"})

	progress, err := svc.DownloadISO(context.Background(), "http://example.com/test.iso", "test.iso")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for i := 0; i < 100; i++ {
		p, _ := svc.GetDownloadProgress(context.Background(), progress.ID)
		if p.Done {
			if p.Error == "" {
				t.Fatal("expected error in progress")
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("download did not complete")
}

func TestDownloadISO_serverErrorStatus(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	client := &mockHTTPDoer{
		doFunc: func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(strings.NewReader("not found")),
			}, nil
		},
	}
	svc := newISOServiceForDownload(mockFS, client, mockIDGen{id: "dl-404"})

	progress, err := svc.DownloadISO(context.Background(), "http://example.com/test.iso", "test.iso")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for i := 0; i < 100; i++ {
		p, _ := svc.GetDownloadProgress(context.Background(), progress.ID)
		if p.Done {
			if p.Error == "" {
				t.Fatal("expected error in progress")
			}
			if !strings.Contains(p.Error, "404") {
				t.Errorf("expected error containing 404, got %q", p.Error)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("download did not complete")
}

func TestGetDownloadProgress_notFound(t *testing.T) {
	t.Parallel()
	svc := newISOServiceForDownload(newDefaultISOFS(), &mockHTTPDoer{}, mockIDGen{id: "x"})

	_, err := svc.GetDownloadProgress(context.Background(), "nonexistent")
	if !errors.Is(err, ErrDownloadNotFound) {
		t.Fatalf("expected ErrDownloadNotFound, got %v", err)
	}
}

type mockEventPublisher struct {
	mu      sync.Mutex
	events  []string
	dataMap []map[string]any
}

func (m *mockEventPublisher) Publish(eventType string, data map[string]any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, eventType)
	m.dataMap = append(m.dataMap, data)
}

func (m *mockEventPublisher) getEvents() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string{}, m.events...)
}

func TestUploadISO_publishesEvent(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	mockFS.createFile = func(name string) (io.WriteCloser, error) {
		return &mockWriteCloser{}, nil
	}

	pub := &mockEventPublisher{}
	svc := &ISOService{
		isoDir:    "/var/lib/kvmd/isos",
		fs:        mockFS,
		client:    &mockHTTPDoer{},
		idGen:     mockIDGen{id: "x"},
		events:    pub,
		downloads: make(map[string]*DownloadProgress),
	}

	body := strings.NewReader("fake iso content")
	_, err := svc.UploadISO(context.Background(), "test.iso", body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	events := pub.getEvents()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0] != "iso.upload.progress" {
		t.Errorf("expected iso.upload.progress event, got %q", events[0])
	}

	pub.mu.Lock()
	data := pub.dataMap[0]
	pub.mu.Unlock()

	if data["filename"] != "test.iso" {
		t.Errorf("expected filename test.iso, got %v", data["filename"])
	}
	if data["percent"] != 100 {
		t.Errorf("expected percent 100, got %v", data["percent"])
	}
	if data["done"] != true {
		t.Errorf("expected done true, got %v", data["done"])
	}
}

func TestDownloadISO_publishesProgressEvents(t *testing.T) {
	t.Parallel()
	mockFS := newDefaultISOFS()
	mockFS.createFile = func(name string) (io.WriteCloser, error) {
		return &mockWriteCloser{}, nil
	}

	content := "fake iso data for download"
	pub := &mockEventPublisher{}
	client := &mockHTTPDoer{
		doFunc: func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Length": []string{fmt.Sprintf("%d", len(content))}},
				Body:       io.NopCloser(strings.NewReader(content)),
			}, nil
		},
	}

	svc := &ISOService{
		isoDir:    "/var/lib/kvmd/isos",
		fs:        mockFS,
		client:    client,
		idGen:     mockIDGen{id: "dl-events"},
		events:    pub,
		downloads: make(map[string]*DownloadProgress),
	}

	_, err := svc.DownloadISO(context.Background(), "http://example.com/test.iso", "test.iso")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// wait for async download to complete
	for i := 0; i < 100; i++ {
		p, err := svc.GetDownloadProgress(context.Background(), "dl-events")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.Done {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	events := pub.getEvents()
	if len(events) == 0 {
		t.Fatal("expected at least 1 event")
	}

	// First event should be start (0%)
	if events[0] != "iso.download.progress" {
		t.Errorf("expected iso.download.progress event, got %q", events[0])
	}

	// Last event should be complete (100%, done=true)
	pub.mu.Lock()
	lastData := pub.dataMap[len(pub.dataMap)-1]
	pub.mu.Unlock()

	if lastData["percent"] != 100 {
		t.Errorf("expected final percent 100, got %v", lastData["percent"])
	}
	if lastData["done"] != true {
		t.Errorf("expected final done true, got %v", lastData["done"])
	}
}
