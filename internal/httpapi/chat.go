package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/herobeniyoutube/chat-api/internal/models"
	"github.com/herobeniyoutube/chat-api/internal/storage/postgresql"

	"github.com/gorilla/mux"
)

func InitControllers(mux *mux.Router) {
	mux.HandleFunc("/chats", createChat).Methods("POST")
	mux.HandleFunc("/chats/{chatId:[0-9]+}/messages", createMessage).Methods("POST")
	mux.HandleFunc("/chats/{chatId:[0-9]+}", getChat).Methods("GET")
	mux.HandleFunc("/chats/{chatId:[0-9]+}", deleteChat).Methods("DELETE")
}

func createChat(w http.ResponseWriter, r *http.Request) {
	chat := &models.ChatCreateRequestDto{}

	if err := decode(r, chat); err != nil {
		RespondBad(w, err.Error())
		return
	}

	if dto, err := postgresql.AddChat(chat); err != nil {
		RespondBad(w, err.Error())
	} else {
		RespondOK(w, dto)
	}
}

func createMessage(w http.ResponseWriter, r *http.Request) {
	message := &models.MessageCreateRequestDto{}

	if err := decode(r, message); err != nil {
		RespondBad(w, err.Error())
		return
	}

	query := mux.Vars(r)
	var (
		err error
		id  int
	)

	if id, err = convert(query["chatId"]); err != nil {
		RespondBad(w, err.Error())
		return
	}

	if dto, err := postgresql.CreateMessage(message, id); err != nil {
		if errors.Is(err, postgresql.RecordNotFound{}) {
			RespondNotFound(w, "Chat no found")
			return
		}

		RespondBad(w, err.Error())
		return
	} else {
		RespondOK(w, dto)
	}
}

func getChat(w http.ResponseWriter, r *http.Request) {
	query := mux.Vars(r)
	var (
		err  error
		id   int
		chat *models.ChatGetResponseDto
		l    int
	)

	if id, err = convert(query["chatId"]); err != nil {
		RespondBad(w, err.Error())
		return
	}

	if l, err = convert(r.URL.Query().Get("limit")); err != nil {
		RespondBad(w, err.Error())
		return
	}

	if chat, err = postgresql.GetChat(l, id); err != nil {
		RespondBad(w, err.Error())
		return
	}

	RespondOK(w, chat)
}

func deleteChat(w http.ResponseWriter, r *http.Request) {
	query := mux.Vars(r)
	var (
		err error
		id  int
	)

	if id, err = convert(query["chatId"]); err != nil {
		RespondBad(w, err.Error())
		return
	}

	if err = postgresql.DeleteChat(id); err != nil {
		RespondBad(w, err.Error())
		return
	}

	RespondNoContent(w)
}

func decode(r *http.Request, d any) error {
	return json.NewDecoder(r.Body).Decode(d)
}

func convert(s string) (int, error) {
	return strconv.Atoi(s)
}
