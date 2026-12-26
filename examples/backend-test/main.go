package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "5050"
	}

	mux := http.NewServeMux()
	handler := func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[HIT] %s %s from %s -> 200 OK", r.Method, r.URL.Path, r.RemoteAddr)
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
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Example test backend listening on http://127.0.0.1:%s (Ctrl+C to simulate DOWN)", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
