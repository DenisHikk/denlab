package handlers

import "net/http"

type ResposeCheckhealth struct {
	Message string `json:"message"`
}

func HandleCheckhealth(w http.ResponseWriter, r *http.Request) {
	ResponseJSON(w, http.StatusOK, Response{
		Status: "ok",
		Data: ResposeCheckhealth {
			Message: "ok",
		},
	})
}
