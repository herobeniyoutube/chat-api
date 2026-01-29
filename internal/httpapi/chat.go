package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/herobeniyoutube/chat-api/internal/models"
	"github.com/herobeniyoutube/chat-api/internal/storage/postgresql"

	"github.com/gorilla/mux"
)

func InitControllers(mux *mux.Router) {
	mux.HandleFunc("/chats", createChat).Methods("POST")

}

func createChat(w http.ResponseWriter, r *http.Request) {
	chat := &models.ChatCreateRequestDto{}

	if err := json.NewDecoder(r.Body).Decode(chat); err != nil {
		RespondBad(w, err.Error())
	}

	if dto, err := postgresql.AddChat(chat); err != nil {
		RespondBad(w, err.Error())
	} else {
		RespondOK(w, dto)
	}
}
