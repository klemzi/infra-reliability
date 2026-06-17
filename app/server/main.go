package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

var delayMs int

func predict(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "only POST allowed", http.StatusMethodNotAllowed)
		return
	}
	// Simulate latency if delayMs is set
	if delayMs > 0 {
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}
	fmt.Fprintf(w, `{"result": "They lied, I do not infer anything."}`)
}

func health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, `{"status": "ok"}`)
}

func ready(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, `{"status": "ready"}`)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	delayStr := os.Getenv("LATENCY_MS")
	if delayStr != "" {
		delayMs, _ = strconv.Atoi(delayStr)
	}

	http.HandleFunc("/predict", predict)
	http.HandleFunc("/healthz", health)
	http.HandleFunc("/readyz", ready)
	log.Printf("server listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
