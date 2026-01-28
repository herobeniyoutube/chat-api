package httpapi

import (
	"encoding/json"
	"github.com/herobeniyoutube/chat-api/internal/models"
	"github.com/herobeniyoutube/chat-api/internal/storage/postgresql"
	"net/http"

	"github.com/gorilla/mux"
)

type response struct {
	info string
	body any
}

func InitControllers(mux *mux.Router) {
	mux.HandleFunc("/api/chat", createChat).Methods("POST")

}

func createChat(h http.ResponseWriter, r *http.Request) {
	chat := &models.ChatCreateDto{}

	if err := json.NewDecoder(r.Body).Decode(chat); err != nil {
		respond(h, nil)
	}

	if err := postgresql.AddChat(chat); err != nil {
		respond(h, nil)
	}

	respond(h, chat)
}

func respond(h http.ResponseWriter, b any) {
	h.Header().Add("Content-Type", "application/json")
	json.NewEncoder(h).Encode(response{info: "bad request", body: b})

}
