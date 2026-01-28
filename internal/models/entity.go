package models

type Chat struct {
	Base
	Title    string `gorm:"not null"`
	Messages []Message
}

type Message struct {
	Base
	ChatID uint
	Text   string
	Chat   Chat
}
