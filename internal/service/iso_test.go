package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"
	"time"
)

type mockFileInfo struct {
	name    string
	size    int64
	modTime time.Time
	isDir   bool
}

func (m mockFileInfo) Name() string      { return m.name }
func (m mockFileInfo) Size() int64       { return m.size }
func (m mockFileInfo) Mode() fs.FileMode { return 0o644 }
func (m mockFileInfo) ModTime() time.Time { return m.modTime }
func (m mockFileInfo) IsDir() bool       { return m.isDir }
func (m mockFileInfo) Sys() any          { return nil }

type mockDirEntry struct {
	info mockFileInfo
}

func (m mockDirEntry) Name() string               { return m.info.name }
func (m mockDirEntry) IsDir() bool                { return m.info.isDir }
func (m mockDirEntry) Type() fs.FileMode          { return 0 }
func (m mockDirEntry) Info() (fs.FileInfo, error)  { return m.info, nil }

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
