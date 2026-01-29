package postgresql

import (
	"errors"

	"github.com/herobeniyoutube/chat-api/internal/models"
	"gorm.io/gorm"
)

type RecordNotFound struct {
}

func (r RecordNotFound) Error() string {
	return "Record not found"
}

func AddChat(c *models.ChatCreateRequestDto) (*models.ChatCreateResponseDto, error) {
	chat := models.Chat{Title: c.Title}
	err := GetDb().Table("chats").Where("title = ?", c.Title).FirstOrCreate(&chat).Error
	if err != nil {
		return nil, err
	}

	return &models.ChatCreateResponseDto{ChatDto: models.ChatDto{
		ID:    chat.ID,
		Title: chat.Title}}, nil
}

func CreateMessage(m *models.MessageCreateRequestDto, chatId int) (*models.MessageCreateResponseDto, error) {
	message := models.Message{ChatID: chatId, Text: m.Text}
	if err := GetDb().First(&models.Chat{}, chatId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, RecordNotFound{}
		}
	}

	err := GetDb().Table("messages").Create(&message).Error
	if err != nil {
		return nil, err
	}

	return &models.MessageCreateResponseDto{MessageDto: models.MessageDto{
		ID:        message.ID,
		ChatID:    message.ChatID,
		Text:      message.Text,
		CreatedAt: message.UpdatedAt}}, nil
}
func GetChat(l int, id int) (*models.ChatGetResponseDto, error) {

	chat := &models.Chat{}

	err := db.Preload("Messages", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at desc").Limit(20)
	}).First(&chat, id).Error

	if err != nil {
		return nil, err
	}

	messagesDto := make([]models.MessageDto, len(chat.Messages))
	for i, val := range chat.Messages {
		messagesDto[i] = models.MessageDto{
			ID:        val.ID,
			ChatID:    val.ChatID,
			Text:      val.Text,
			CreatedAt: val.CreatedAt,
		}
	}

	return &models.ChatGetResponseDto{
		Chat: models.ChatDto{
			ID:    chat.ID,
			Title: chat.Title,
		},
		Messages: messagesDto}, nil

}

func DeleteChat(id int) error {
	return db.Delete(&models.Chat{}, id).Error
}
