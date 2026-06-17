package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var defaultLatencyMs int
var memoryMB int

// metrics definitions
var requestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "predict_requests_total",
	Help: "Total number of /predict requests",
}, []string{"status_code"})

var predictLatencySeconds = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name:    "predict_latency_seconds",
	Help:    "Latency of /predict requests in seconds",
	Buckets: []float64{0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 20},
}, []string{"status_code"})

var inflightPredictRequests = promauto.NewGauge(prometheus.GaugeOpts{
	Name: "inflight_predict_requests",
	Help: "Number of in-flight /predict requests",
})

var errorTotal = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "predict_errors_total",
	Help: "Total number of errors in /predict requests",
}, []string{"status_code"})
// end of metrics definitions

// predict handler that simulates a prediction endpoint
func predict(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	statusCode := "200"
	inflightPredictRequests.Inc()
	defer func() {
		inflightPredictRequests.Dec()
		predictLatencySeconds.WithLabelValues(statusCode).Observe(time.Since(start).Seconds())
	}()

	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		statusCode = "405"
		requestsTotal.WithLabelValues(statusCode).Inc()
		errorTotal.WithLabelValues(statusCode).Inc()
		http.Error(w, `{"status": "error", "message": "only POST allowed"}`, http.StatusMethodNotAllowed)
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

	requestsTotal.WithLabelValues(statusCode).Inc()
	fmt.Fprintf(w, `{"status": "success", "message": {"prediction": "stubbed", "latency_ms": %d, "memory_mb": %d}}`, defaultLatencyMs, memoryMB)
}

// health handler for liveness probe
func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"status": "ok"}`)
}

// ready handler for readiness probe
func ready(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"status": "ready"}`)
}

// memory consumer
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

// helper function to parse environment variables as integers with defaults
func parseEnvInt(key string, defaultValue int) (int, error) {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.Atoi(valueStr)
	if err != nil {
		return 0, fmt.Errorf("invalid value for %s %q: %w", key, valueStr, err)
	}

	if parsed < 0 {
		return 0, fmt.Errorf("%s must be non-negative", key)
	}

	return parsed, nil
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	var err error
	defaultLatencyMs, err = parseEnvInt("LATENCY_MS", 0)
	if err != nil {
		log.Fatal(err)
	}

	memoryMB, err = parseEnvInt("MEMORY_MB", 0)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/predict", predict)
	http.HandleFunc("/healthz", health)
	http.HandleFunc("/readyz", ready)
	http.Handle("/metrics", promhttp.Handler())
	log.Printf("server listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
