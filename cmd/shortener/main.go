package main

import (
	"log"
	"net/http"
	"time"

	"shortener/internal/app"
)

func main() {
	h, err := app.New("http://localhost:8080")
	if err != nil {
		log.Fatal(err)
	}
	s := &http.Server{Addr: "localhost:8080", Handler: h, ReadHeaderTimeout: 5 * time.Second}
	log.Print("Сервис запущен на http://localhost:8080")
	log.Fatal(s.ListenAndServe())
}
