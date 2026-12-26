package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":  "ok",
			"service": "backend-test",
			"path":    r.URL.Path,
			"time":    time.Now().Format(time.RFC3339),
		})
	}
	mux.HandleFunc("/", handler)
	mux.HandleFunc("/health", handler)

	srv := &http.Server{
		Addr:              ":5000",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Example test backend listening on http://127.0.0.1:5000 (Ctrl+C to simulate DOWN)")
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
