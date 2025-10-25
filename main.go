package main

import (
	"log"
	"net/http"

	"petproject.ru/actionPublisher/handlers"
	"petproject.ru/actionPublisher/services"
)

func main() {
	service := services.NewEventService()
	eventHandler := handlers.NewEventHandler(service)

	http.HandleFunc("/registerEvent", eventHandler.RegisterMessageEventHandler)

	log.Println("Server started on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
