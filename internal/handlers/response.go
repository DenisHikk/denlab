package handlers

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Status string `json:"status"`
	Data any `json:"data"`
}

func ResponseJSON(w http.ResponseWriter, status int, resp Response) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
