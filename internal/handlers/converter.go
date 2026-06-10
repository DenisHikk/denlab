package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/DenisHikk/habr-articlies-to-md/internal/htmltomd"
)

type RequestConverter struct {
	URL string `json:"url"`
}

type ResponseConverter struct {
	Title string `json:"title"`
	Content string `json:"content"`
}

func HandleConverter(w http.ResponseWriter, r *http.Request) {
	var converter RequestConverter
	err := json.NewDecoder(r.Body).Decode(&converter)
	if err != nil {
		slog.Error("Wrong requests", "error", err)
		http.Error(w, "Wrong request", http.StatusBadRequest)
		return
	}
	md, err := htmltomd.HTMLToMd(converter.URL)
	if err != nil {
		slog.Error("I can't parse", "err", err)
		http.Error(w, "I can't parse", http.StatusInternalServerError)
		return
	}

	ResponseJSON(w, http.StatusOK, Response{
		Status: "OK",
		Data: ResponseConverter {
			Title: md.Title,
			Content: md.Content,
		},
	})
}
