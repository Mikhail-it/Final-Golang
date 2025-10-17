package server

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"go_final_project/pkg/api"
)

func Run() {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	api.Init()

	webDir := "./web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	addr := fmt.Sprintf(":%s", port)
	fmt.Printf("Сервер запущен в %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
