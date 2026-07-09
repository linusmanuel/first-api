package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type MessageResponse struct {
	Message string `json: "message"`
}

type HealthResponse struct {
	Status string `json: "status"`
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(MessageResponse{
		Message: "Hello FlyRank, I'm glad to be here!",
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(HealthResponse{
		Status: "ok",
	})
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/health", healthHandler)

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
