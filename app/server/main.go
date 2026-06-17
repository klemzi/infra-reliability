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
var memoryMB int

func predict(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	// Simulate memory consumption if memoryMB is set
	memoryBlock := consumeMemory(memoryMB)
	defer func() {
		_ = memoryBlock
	}()

	// Simulate latency if delayMs is set
	if defaultLatencyMs > 0 {
		time.Sleep(time.Duration(defaultLatencyMs) * time.Millisecond)
	}
	fmt.Fprintf(w, `{"result": "stubbed-model-inference", "status": "success", "latency_ms": %d, "memory_mb": %d}`, defaultLatencyMs, memoryMB)
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status": "ok"}`)
}

func ready(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status": "ready"}`)
}

func consumeMemory(memoryMB int) []byte {
	if memoryMB <= 0 {
		return nil
	}

	size := memoryMB * 1024 * 1024
	block := make([]byte, size)

	// Touch each page to ensure it's allocated
	for i := 0; i < size; i += 4096 {
		block[i] = 1
	}

	return block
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

	memoryStr := os.Getenv("MEMORY_MB")
	if memoryStr != "" {
		memoryMB, _ = strconv.Atoi(memoryStr)
	}

	http.HandleFunc("/predict", predict)
	http.HandleFunc("/healthz", health)
	http.HandleFunc("/readyz", ready)
	log.Printf("server listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
