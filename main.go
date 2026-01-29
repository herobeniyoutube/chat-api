package main

import (
	"fmt"
	"github.com/herobeniyoutube/chat-api/internal/httpapi"
	"github.com/herobeniyoutube/chat-api/internal/storage/postgresql"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	_ "github.com/gorilla/mux"
)

func main() {
	router := mux.NewRouter()

	httpapi.InitControllers(router)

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
