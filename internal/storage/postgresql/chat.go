package postgresql

import (
	"github.com/herobeniyoutube/chat-api/internal/models"
)

func AddChat(chat *models.ChatCreateRequestDto) (*models.ChatCreateResponseDto, error) {
	temp := models.Chat{Title: chat.Title}
	err := GetDb().Table("chats").Where("title = ?", chat.Title).FirstOrCreate(&temp).Error
	if err != nil {
		return nil, err
	}

	return &models.ChatCreateResponseDto{ID: temp.ID, Title: temp.Title}, nil
}

func CreateMessage(m *models.MessageCreateRequestDto, chatId int) (*models.MessageCreateResponseDto, error) {
	message := models.Message{ChatID: chatId, Text: m.Text}
	err := GetDb().Table("messages").Create(&message).Error
	if err != nil {
		return nil, err
	}

	return &models.MessageCreateResponseDto{ID: message.ID, ChatID: message.ChatID, Text: message.Text}, nil
}
