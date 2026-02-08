package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var ErrInvalidISOExtension = errors.New("file must have .iso extension")

type ISOInfo struct {
	Name     string    `json:"name"`
	Size     int64     `json:"size_bytes"`
	Modified time.Time `json:"modified"`
}

type isoFS interface {
	ReadDir(name string) ([]fs.DirEntry, error)
	Stat(name string) (fs.FileInfo, error)
	CreateFile(name string) (io.WriteCloser, error)
}

type osFS struct{}

func (osFS) ReadDir(name string) ([]fs.DirEntry, error) {
	return os.ReadDir(name)
}

func (osFS) Stat(name string) (fs.FileInfo, error) {
	return os.Stat(name)
}

func (osFS) CreateFile(name string) (io.WriteCloser, error) {
	return os.Create(name)
}

type ISOService struct {
	isoDir string
	fs     isoFS
}

func NewISOService(isoDir string) *ISOService {
	return &ISOService{isoDir: isoDir, fs: osFS{}}
}

func newISOServiceWithFS(isoDir string, f isoFS) *ISOService {
	return &ISOService{isoDir: isoDir, fs: f}
}

func (s *ISOService) ListISOs(ctx context.Context) ([]ISOInfo, error) {
	entries, err := s.fs.ReadDir(s.isoDir)
	if err != nil {
		return nil, fmt.Errorf("read iso directory: %w", err)
	}

	result := make([]ISOInfo, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(strings.ToLower(entry.Name()), ".iso") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		result = append(result, ISOInfo{
			Name:     entry.Name(),
			Size:     info.Size(),
			Modified: info.ModTime(),
		})
	}
	return result, nil
}

func (s *ISOService) UploadISO(ctx context.Context, filename string, r io.Reader) (*ISOInfo, error) {
	if !strings.HasSuffix(strings.ToLower(filename), ".iso") {
		return nil, ErrInvalidISOExtension
	}

	destPath := filepath.Join(s.isoDir, filepath.Base(filename))

	f, err := s.fs.CreateFile(destPath)
	if err != nil {
		return nil, fmt.Errorf("create iso file: %w", err)
	}
	defer f.Close()

	written, err := io.Copy(f, r)
	if err != nil {
		return nil, fmt.Errorf("write iso file: %w", err)
	}

	info, err := s.fs.Stat(destPath)
	if err != nil {
		return &ISOInfo{
			Name:     filepath.Base(filename),
			Size:     written,
			Modified: time.Now(),
		}, nil
	}

	return &ISOInfo{
		Name:     filepath.Base(filename),
		Size:     info.Size(),
		Modified: info.ModTime(),
	}, nil
}
