package handlers

import (
	"log/slog"
	"net/http"
)

func Health(w http.ResponseWriter, r *http.Request) {
	slog.Info("HTTP request received",
		"method", r.Method,
		"path", r.URL.Path,
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(`{"status":"ok"}`))
	if err != nil {
		slog.Error("HTTP server failed", "Error", err)
		return
	}
}
