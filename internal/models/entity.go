package models

type Chat struct {
	Base
	Title    string    `gorm:"size:200;uniqueIndex;not null; check:length(title) >= 1"`
	Messages []Message `gorm:"constraint:OnDelete:CASCADE;"`
}

type Message struct {
	Base
	ChatID int
	Text   string `gorm:"not null;check:length(text) >= 1;size:5000"`
	Chat   Chat   `gorm:"constraint:OnDelete:CASCADE;"`
}
