package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

// routes holds every route of the application. What the pages call goes under /api/.
func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/api/health", healthHandler)
	return mux
}

// newServer builds the HTTP server for the given port, with a header timeout against slow clients.
func newServer(port string) *http.Server {
	return &http.Server{
		Addr:              ":" + port,
		Handler:           routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(newServer(port).ListenAndServe())
}
