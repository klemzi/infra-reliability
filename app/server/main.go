package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func predict(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "only POST allowed", http.StatusMethodNotAllowed)
		return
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

	http.HandleFunc("/predict", predict)
	http.HandleFunc("/healthz", health)
	http.HandleFunc("/readyz", ready)
	log.Printf("server listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
