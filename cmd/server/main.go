//package server

package main

import (
	"log"
	"net/http"
	"os"

	"github.com/farman-arefin-tamim/go-cicd-demo/internal/handler"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("server listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler.NewRouter()))
}
