package models

import "time"

type ChatCreateRequestDto struct {
	Title string `json:"title"`
}
type ChatCreateResponseDto struct {
	ChatDto
}

type ChatDto struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

type ChatGetResponseDto struct {
	Chat     ChatDto
	Messages []MessageDto
}

type MessageCreateRequestDto struct {
	Text string `json:"text"`
}

type MessageCreateResponseDto struct {
	MessageDto
}

type MessageDto struct {
	ID        int       `json:"id"`
	ChatID    int       `json:"chatId"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
}
