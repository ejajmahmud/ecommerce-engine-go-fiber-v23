package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type StatusResponse struct {
	App      string `json:"app"`
	Tech     string `json:"tech"`
	Category string `json:"category"`
	Status   string `json:"status"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	resp := StatusResponse{
		App:      "ecommerce-engine-go-fiber-v23",
		Tech:     "Go / Fiber Framework",
		Category: "E-Commerce Operations Platform",
		Status:   "operational",
	}
	json.NewEncoder(w).Encode(resp)
}

func main() {
	http.HandleFunc("/api/health", healthHandler)
	fmt.Println("[ecommerce-engine-go-fiber-v23] Go Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
