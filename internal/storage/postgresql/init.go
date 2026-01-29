package postgresql

import (
	"fmt"
	"os"

	"github.com/herobeniyoutube/chat-api/internal/config"
	"github.com/herobeniyoutube/chat-api/internal/models"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

func Init() error {

	if os.Getenv("go_env") == "development" {
		if err := godotenv.Load(); err != nil {
			fmt.Print(err)
		}
	}

	conn, err := gorm.Open(postgres.Open(config.BuildPostgresUrl()))
	if err != nil {
		fmt.Print(err)
		return err
	}

	db = conn
	db.AutoMigrate(&models.Chat{}, &models.Message{})
	return nil
}

func GetDb() *gorm.DB {
	return db
}
