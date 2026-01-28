package config

import (
	"fmt"
	"os"
)

func BuildPostgresUrl() string {
	dbHost := os.Getenv("db_host")
	username := os.Getenv("db_user")
	dbName := os.Getenv("db_name")
	password := os.Getenv("db_pass")
	dbPort := os.Getenv("db_port")
	sslMode := "disable"

	dbUri := fmt.Sprintf(
		"host=%s port=%s user=%s dbname=%s password=%s sslmode=%s",
		dbHost, dbPort, username, dbName, password, sslMode,
	)

	if os.Getenv("go_env") == "development" {
		fmt.Println(dbUri)
	}

	return dbUri
}
