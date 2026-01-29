package models

type Chat struct {
	Base
	Title    string `gorm:"uniqueIndex;not null"`
	Messages []Message
}

type Message struct {
	Base
	ChatID uint
	Text   string
	Chat   Chat
}
