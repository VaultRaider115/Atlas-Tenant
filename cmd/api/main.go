package main

import (
	"log/slog"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	slog.Info("Starting Atlas-Tenant server", "address", ":8080")

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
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
	})

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		slog.Error("Failed to start HTTP server", "Error", err)
		panic(err)
	}
}
