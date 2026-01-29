package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/herobeniyoutube/chat-api/internal/models"
)

func RespondOK(w http.ResponseWriter, body any) {
	writeJSON(w, http.StatusOK, body)
}

func RespondNoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func RespondBad(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: msg})
}

func RespondNotFound(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusNotFound, models.ErrorResponse{Error: msg})
}

func RespondServerError(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusInternalServerError, models.ErrorResponse{Error: msg})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
