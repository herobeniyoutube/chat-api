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

// @Summary Содание чата
// @Description создает новый чат и возвращает его айди и название
// @Tags chats
// @Accept json
// @Produce json
// @Param payload body models.ChatCreateRequestDto true "Chat payload"
// @Success 200 {object} models.ChatCreateResponseDto
// @Failure 400 {object} models.ErrorResponse
// @Router /chats [post]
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

// @Summary Создать сообщение
// @Description Добавляет сообщение в чат и возвращает сообщение с айди чата и айди сообщения
// @Tags messages
// @Accept json
// @Produce json
// @Param chatId path int true "Chat ID"
// @Param payload body models.MessageCreateRequestDto true "Message payload"
// @Success 200 {object} models.MessageCreateResponseDto
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /chats/{chatId}/messages [post]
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

// @Summary Получить чат
// @Description Получает чат и последние сообщения по лимиту
// @Tags chats
// @Accept json
// @Produce json
// @Param chatId path int true "Chat ID"
// @Param limit query int true "Message limit"
// @Success 200 {object} models.ChatGetResponseDto
// @Failure 400 {object} models.ErrorResponse
// @Router /chats/{chatId} [get]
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
		l = 20
	}

	if l > 100 {
		l = 100
	} else if l == 0 {
		l = 1
	}

	if chat, err = postgresql.GetChat(l, id); err != nil {
		RespondBad(w, err.Error())
		return
	}

	RespondOK(w, chat)
}

// @Summary Удалить чат
// @Description Удалить чат по айди и все связанные сообщения
// @Tags chats
// @Produce json
// @Param chatId path int true "Chat ID"
// @Success 204
// @Failure 400 {object} models.ErrorResponse
// @Router /chats/{chatId} [delete]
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
