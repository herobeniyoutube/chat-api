package models

type ChatCreateRequestDto struct {
	Title string `json:"title"`
}
type ChatCreateResponseDto struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

type MessageCreateRequestDto struct {
	Text string `json:"text"`
}

type MessageCreateResponseDto struct {
	ID     int    `json:"id"`
	ChatID int    `json:"chatId"`
	Text   string `json:"text"`
}
