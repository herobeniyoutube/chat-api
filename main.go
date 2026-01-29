package main

import (
	"fmt"
	"net/http"
	"os"

	_ "github.com/herobeniyoutube/chat-api/docs"
	"github.com/herobeniyoutube/chat-api/internal/httpapi"
	"github.com/herobeniyoutube/chat-api/internal/storage/postgresql"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title chat-api
// @version 1.0
// @basePath /
// @schemes http
func main() {
	router := mux.NewRouter()

	router.Use(httpapi.LoggingMiddleware)
	httpapi.InitControllers(router)
	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	if err := postgresql.Init(); err != nil {
		panic("DB connection failed" + err.Error())
	}

	port := os.Getenv("port")
	if port == "" {
		panic("App's port can't be empty")
	}

	fmt.Printf("Listening to %s\n", port)
	err := http.ListenAndServe(":"+port, router)

	if err != nil {
		panic("Couldn't start the server: " + err.Error())
	}
}
