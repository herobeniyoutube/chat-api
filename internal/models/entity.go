package models

type Chat struct {
	Base
	Title    string `gorm:"uniqueIndex;not null"`
	Messages []Message
}

type Message struct {
	Base
	ChatID int
	Text   string `gorm:"not null"`
	Chat   Chat   `gorm:"constraint:OnDelete:CASCADE;"`
}
