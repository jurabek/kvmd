package handler

import (
	"io"
	"io/fs"
	"log/slog"
	"net/http"
)

// StaticHandler serves the React SPA from embedded filesystem
type StaticHandler struct {
	fs http.FileSystem
}

// NewStaticHandler creates a new static file handler for the React SPA
// Pass the embedded filesystem from the static package
func NewStaticHandler(embedFS fs.FS) *StaticHandler {
	// Get the sub-filesystem for web/dist
	sub, err := fs.Sub(embedFS, "web/dist")
	if err != nil {
		// If embedding fails (e.g., during development without built assets),
		// log a warning but continue - the handler will serve 404s
		slog.Warn("failed to get web/dist sub-filesystem, SPA will not be available", slog.String("error", err.Error()))
		sub = embedFS
	}

	return &StaticHandler{
		fs: http.FS(sub),
	}
}

// ServeHTTP handles requests for static assets and SPA routing
func (h *StaticHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	urlPath := r.URL.Path

	// Try to serve the file directly
	file, err := h.fs.Open(urlPath)
	if err != nil {
		// File not found, serve index.html for SPA routing
		http.FileServer(h.fs).ServeHTTP(w, r)
		return
	}
	defer file.Close()

	// Get file info to check if it's a directory
	stat, err := file.Stat()
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	// If it's a directory, serve index.html
	if stat.IsDir() {
		http.FileServer(h.fs).ServeHTTP(w, r)
		return
	}

	// Check if the file implements ReadSeeker
	rs, ok := file.(io.ReadSeeker)
	if !ok {
		// Fall back to FileServer if not a ReadSeeker
		http.FileServer(h.fs).ServeHTTP(w, r)
		return
	}

	// Serve the file with proper content type
	http.ServeContent(w, r, urlPath, stat.ModTime(), rs)
}
