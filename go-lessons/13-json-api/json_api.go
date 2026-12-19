package main

import (
	"encoding/json"
	"net/http"
)

type CreateItemRequest struct {
	Name  string `json:"name"`
	Price int    `json:"price"`
}

type Item struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		http.Error(w, "could not encode response", http.StatusInternalServerError)
	}
}

func createItem(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request CreateItemRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	if request.Name == "" || request.Price < 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "name is required and price must be non-negative"})
		return
	}

	writeJSON(w, http.StatusCreated, Item{ID: 1, Name: request.Name, Price: request.Price})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /items", createItem)
	http.ListenAndServe(":8082", mux)
}
