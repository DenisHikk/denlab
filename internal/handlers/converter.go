package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/DenisHikk/habr-articlies-to-md/internal/htmltomd"
)

const (
	maxRequestBodyBytes      = 4096
	maxConcurrentConversions = 4
	acquireTimeout           = 5 * time.Second
)

var conversionSemaphore = make(chan struct{}, maxConcurrentConversions)

type RequestConverter struct {
	URL string `json:"url"`
}

type ResponseConverter struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func HandleConverter(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var converter RequestConverter
	err := json.NewDecoder(r.Body).Decode(&converter)
	if err != nil {
		slog.Error("Wrong requests", "error", err)
		http.Error(w, "Wrong request", http.StatusBadRequest)
		return
	}

	if err := htmltomd.ValidateURL(converter.URL); err != nil {
		slog.Warn("Rejected non-habr url", "url", converter.URL, "err", err)
		http.Error(w, "Ссылка должна вести на статью habr.com", http.StatusBadRequest)
		return
	}

	if !converterRateLimiter.allow(clientIP(r), time.Now()) {
		w.Header().Set("Retry-After", "60")
		http.Error(w, "Слишком много запросов, попробуйте позже", http.StatusTooManyRequests)
		return
	}

	timer := time.NewTimer(acquireTimeout)
	defer timer.Stop()
	select {
	case conversionSemaphore <- struct{}{}:
		defer func() { <-conversionSemaphore }()
	case <-r.Context().Done():
		return
	case <-timer.C:
		w.Header().Set("Retry-After", "5")
		http.Error(w, "Сервис занят, попробуйте позже", http.StatusServiceUnavailable)
		return
	}

	md, err := htmltomd.HTMLToMd(r.Context(), converter.URL)
	if err != nil {
		writeConverterError(w, err)
		return
	}

	ResponseJSON(w, http.StatusOK, Response{
		Status: "OK",
		Data: ResponseConverter{
			Title:   md.Title,
			Content: md.Content,
		},
	})
}

func writeConverterError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, htmltomd.ErrInvalidURL):
		http.Error(w, "Ссылка должна вести на статью habr.com", http.StatusBadRequest)
	case errors.Is(err, htmltomd.ErrArticleNotFound):
		http.Error(w, "Статья не найдена", http.StatusNotFound)
	case errors.Is(err, htmltomd.ErrArticleTooLarge):
		http.Error(w, "Статья слишком большая", http.StatusRequestEntityTooLarge)
	case errors.Is(err, htmltomd.ErrUpstreamRateLimited):
		w.Header().Set("Retry-After", "60")
		http.Error(w, "Хабр ограничил частоту запросов, попробуйте позже", http.StatusServiceUnavailable)
	case errors.Is(err, htmltomd.ErrEmptyArticle):
		slog.Error("I can't parse", "err", err)
		http.Error(w, "Не удалось найти текст статьи", http.StatusUnprocessableEntity)
	case errors.Is(err, htmltomd.ErrUpstream):
		slog.Error("Upstream error", "err", err)
		http.Error(w, "Не удалось загрузить статью с Хабра", http.StatusBadGateway)
	default:
		slog.Error("I can't parse", "err", err)
		http.Error(w, "Не удалось преобразовать статью", http.StatusInternalServerError)
	}
}
