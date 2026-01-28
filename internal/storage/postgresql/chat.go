package postgresql

import (
	"github.com/herobeniyoutube/chat-api/internal/models"
)

type chatFound struct {
	errorText string
}

func (c chatFound) Error() string {
	return c.errorText
}

func AddChat(chat *models.ChatCreateDto) error {

	temp := new(models.Chat)
	temp.Title = chat.Title
	dbErr := GetDb().Table("chats").Where("title = ?", chat.Title).FirstOrCreate(temp).Error
	if dbErr != nil {
		return chatFound{errorText: "Chat with title" + chat.Title + "has been created already"}
	}

	return nil
}
