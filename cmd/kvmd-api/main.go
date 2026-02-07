package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/jurabek/kvmd/internal/handler"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	mux := http.NewServeMux()
	handler.AddHealthRoute(mux)

	addr := ":8080"
	slog.Info("starting kvmd-api server", slog.String("addr", addr))

	if err := http.ListenAndServe(addr, mux); err != nil {
		slog.Error("server failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
