package main

import (
	"fmt"
	"log"
	"net/http"
)

func predict(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "only POST allowed", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintf(w, `{"result": "They lied, I do not infer anything."}`)
}

func main() {
	http.HandleFunc("/predict", predict)

	log.Println("server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
