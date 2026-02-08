package handler

import (
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

// StaticHandler serves the React SPA from embedded filesystem
type StaticHandler struct {
	fs http.FileSystem
}

// NewStaticHandler creates a new static file handler for the React SPA
// Pass the embedded filesystem from the static package
func NewStaticHandler(embedFS fs.FS) *StaticHandler {
	// Get the sub-filesystem for dist
	sub, err := fs.Sub(embedFS, "dist")
	if err != nil {
		// If embedding fails (e.g., during development without built assets),
		// log a warning but continue - the handler will serve 404s
		slog.Warn("failed to get dist sub-filesystem, SPA will not be available", slog.String("error", err.Error()))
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
		// File not found - for SPA routing, serve index.html for all non-file requests
		// First, check if it might be an asset file (has extension)
		if len(urlPath) > 0 && urlPath[len(urlPath)-1] != '/' {
			// Has a trailing segment without / - check if it looks like a file
			// If it doesn't have a file extension, treat it as an SPA route
			lastSlash := strings.LastIndex(urlPath, "/")
			if lastSlash >= 0 && !strings.Contains(urlPath[lastSlash:], ".") {
				// No file extension, serve index.html for SPA routing
				h.serveIndexHTML(w)
				return
			}
		}
		// For other cases, try FileServer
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
		h.serveIndexHTML(w)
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

// serveIndexHTML serves the index.html file for SPA routing
func (h *StaticHandler) serveIndexHTML(w http.ResponseWriter) {
	index, err := h.fs.Open("index.html")
	if err != nil {
		slog.Error("index.html not found", slog.String("error", err.Error()))
		http.Error(w, "SPA not available", http.StatusNotFound)
		return
	}
	defer index.Close()

	stat, err := index.Stat()
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	// Serve the file with proper content type
	rs, ok := index.(io.ReadSeeker)
	if !ok {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(w, &http.Request{URL: &url.URL{Path: "/index.html"}}, "index.html", stat.ModTime(), rs)
}
