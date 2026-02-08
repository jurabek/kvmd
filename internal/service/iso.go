package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jurabek/kvmd/internal/uid"
)

var (
	ErrInvalidISOExtension = errors.New("file must have .iso extension")
	ErrDownloadNotFound    = errors.New("download not found")
)

type ISOInfo struct {
	Name     string    `json:"name"`
	Size     int64     `json:"size_bytes"`
	Modified time.Time `json:"modified"`
}

type DownloadProgress struct {
	ID              string `json:"id"`
	Filename        string `json:"filename"`
	BytesDownloaded int64  `json:"bytes_downloaded"`
	TotalBytes      int64  `json:"total_bytes"`
	Percent         int    `json:"percent"`
	Done            bool   `json:"done"`
	Error           string `json:"error,omitempty"`
}

type isoFS interface {
	ReadDir(name string) ([]fs.DirEntry, error)
	Stat(name string) (fs.FileInfo, error)
	CreateFile(name string) (io.WriteCloser, error)
}

type httpDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

type idGenerator interface {
	New() string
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
	isoDir    string
	fs        isoFS
	client    httpDoer
	idGen     idGenerator
	events    eventPublisher
	mu        sync.RWMutex
	downloads map[string]*DownloadProgress
}

func NewISOService(isoDir string) *ISOService {
	return &ISOService{
		isoDir:    isoDir,
		fs:        osFS{},
		client:    &http.Client{},
		idGen:     uid.Generator{},
		downloads: make(map[string]*DownloadProgress),
	}
}

func NewISOServiceWithEvents(isoDir string, pub eventPublisher) *ISOService {
	return &ISOService{
		isoDir:    isoDir,
		fs:        osFS{},
		client:    &http.Client{},
		idGen:     uid.Generator{},
		events:    pub,
		downloads: make(map[string]*DownloadProgress),
	}
}

func newISOServiceWithFS(isoDir string, f isoFS) *ISOService {
	return &ISOService{
		isoDir:    isoDir,
		fs:        f,
		client:    &http.Client{},
		idGen:     uid.Generator{},
		downloads: make(map[string]*DownloadProgress),
	}
}

func (s *ISOService) publishEvent(eventType string, data map[string]any) {
	if s.events != nil {
		s.events.Publish(eventType, data)
	}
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

func (s *ISOService) DownloadISO(ctx context.Context, url, filename string) (*DownloadProgress, error) {
	if !strings.HasSuffix(strings.ToLower(filename), ".iso") {
		return nil, ErrInvalidISOExtension
	}

	id := s.idGen.New()
	progress := &DownloadProgress{
		ID:       id,
		Filename: filepath.Base(filename),
	}

	s.mu.Lock()
	s.downloads[id] = progress
	s.mu.Unlock()

	go s.runDownload(url, filepath.Base(filename), progress)

	return &DownloadProgress{
		ID:       progress.ID,
		Filename: progress.Filename,
	}, nil
}

func (s *ISOService) GetDownloadProgress(ctx context.Context, id string) (*DownloadProgress, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.downloads[id]
	if !ok {
		return nil, ErrDownloadNotFound
	}

	return &DownloadProgress{
		ID:              p.ID,
		Filename:        p.Filename,
		BytesDownloaded: p.BytesDownloaded,
		TotalBytes:      p.TotalBytes,
		Percent:         p.Percent,
		Done:            p.Done,
		Error:           p.Error,
	}, nil
}

func (s *ISOService) runDownload(url, filename string, progress *DownloadProgress) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		progress.Error = fmt.Sprintf("create request: %v", err)
		progress.Done = true
		s.publishEvent("iso.download.progress", map[string]any{
			"filename": progress.Filename,
			"bytes":    progress.BytesDownloaded,
			"total":    progress.TotalBytes,
			"percent":  progress.Percent,
			"done":     true,
			"error":    progress.Error,
		})
		return
	}

	resp, err := s.client.Do(req)
	if err != nil {
		progress.Error = fmt.Sprintf("download failed: %v", err)
		progress.Done = true
		s.publishEvent("iso.download.progress", map[string]any{
			"filename": progress.Filename,
			"bytes":    progress.BytesDownloaded,
			"total":    progress.TotalBytes,
			"percent":  progress.Percent,
			"done":     true,
			"error":    progress.Error,
		})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		progress.Error = fmt.Sprintf("server returned %d", resp.StatusCode)
		progress.Done = true
		s.publishEvent("iso.download.progress", map[string]any{
			"filename": progress.Filename,
			"bytes":    progress.BytesDownloaded,
			"total":    progress.TotalBytes,
			"percent":  progress.Percent,
			"done":     true,
			"error":    progress.Error,
		})
		return
	}

	totalBytes := int64(0)
	if cl := resp.Header.Get("Content-Length"); cl != "" {
		totalBytes, _ = strconv.ParseInt(cl, 10, 64)
	}
	progress.TotalBytes = totalBytes

	s.publishEvent("iso.download.progress", map[string]any{
		"filename": progress.Filename,
		"bytes":    0,
		"total":    totalBytes,
		"percent":  0,
		"done":     false,
	})

	destPath := filepath.Join(s.isoDir, filename)
	f, err := s.fs.CreateFile(destPath)
	if err != nil {
		progress.Error = fmt.Sprintf("create file: %v", err)
		progress.Done = true
		s.publishEvent("iso.download.progress", map[string]any{
			"filename": progress.Filename,
			"bytes":    progress.BytesDownloaded,
			"total":    progress.TotalBytes,
			"percent":  progress.Percent,
			"done":     true,
			"error":    progress.Error,
		})
		return
	}
	defer f.Close()

	buf := make([]byte, 32*1024)
	lastPercent := -1
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := f.Write(buf[:n]); writeErr != nil {
				progress.Error = fmt.Sprintf("write file: %v", writeErr)
				progress.Done = true
				s.publishEvent("iso.download.progress", map[string]any{
					"filename": progress.Filename,
					"bytes":    progress.BytesDownloaded,
					"total":    progress.TotalBytes,
					"percent":  progress.Percent,
					"done":     true,
					"error":    progress.Error,
				})
				return
			}
			progress.BytesDownloaded += int64(n)
			if totalBytes > 0 {
				progress.Percent = int(progress.BytesDownloaded * 100 / totalBytes)
			}
			if progress.Percent > lastPercent {
				lastPercent = progress.Percent
				s.publishEvent("iso.download.progress", map[string]any{
					"filename": progress.Filename,
					"bytes":    progress.BytesDownloaded,
					"total":    progress.TotalBytes,
					"percent":  progress.Percent,
					"done":     false,
				})
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			progress.Error = fmt.Sprintf("read body: %v", readErr)
			progress.Done = true
			s.publishEvent("iso.download.progress", map[string]any{
				"filename": progress.Filename,
				"bytes":    progress.BytesDownloaded,
				"total":    progress.TotalBytes,
				"percent":  progress.Percent,
				"done":     true,
				"error":    progress.Error,
			})
			return
		}
	}

	progress.Percent = 100
	progress.Done = true
	slog.Info("iso download complete", slog.String("filename", filename), slog.Int64("bytes", progress.BytesDownloaded))
	s.publishEvent("iso.download.progress", map[string]any{
		"filename": progress.Filename,
		"bytes":    progress.BytesDownloaded,
		"total":    progress.TotalBytes,
		"percent":  100,
		"done":     true,
	})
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

	s.publishEvent("iso.upload.progress", map[string]any{
		"filename": filepath.Base(filename),
		"bytes":    written,
		"total":    written,
		"percent":  100,
		"done":     true,
	})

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
