package postgresql

import (
	"github.com/herobeniyoutube/chat-api/internal/models"
)

func AddChat(chat *models.ChatCreateRequestDto) (*models.ChatCreateResponseDto, error) {
	temp := new(models.Chat)
	temp.Title = chat.Title
	err := GetDb().Table("chats").Where("title = ?", chat.Title).FirstOrCreate(temp).Error
	if err != nil {
		return nil, err
	}

	return &models.ChatCreateResponseDto{Id: temp.ID, Title: temp.Title}, nil
}
