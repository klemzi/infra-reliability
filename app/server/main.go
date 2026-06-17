package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

var defaultLatencyMs int

func predict(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "only POST allowed", http.StatusMethodNotAllowed)
		return
	}
	// Simulate latency if delayMs is set
	if defaultLatencyMs > 0 {
		time.Sleep(time.Duration(defaultLatencyMs) * time.Millisecond)
	}
	fmt.Fprintf(w, `{"result": "They lied, I do not infer anything."}`)
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status": "ok"}`)
}

func ready(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status": "ready"}`)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	latencyStr := os.Getenv("DEFAULT_LATENCY_MS")
	if latencyStr != "" {
		defaultLatencyMs, _ = strconv.Atoi(latencyStr)
	}

	http.HandleFunc("/predict", predict)
	http.HandleFunc("/healthz", health)
	http.HandleFunc("/readyz", ready)
	log.Printf("server listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
