package handlers

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Status string `json:"status"`
	Data   any    `json:"data,omitempty"`
	Error  string `json:"error,omitempty"`
}

func ResponseJSON(w http.ResponseWriter, status int, resp Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func ErrorJSON(w http.ResponseWriter, status int, message string) {
	ResponseJSON(w, status, Response{
		Status: "error",
		Error:  message,
	})
}
