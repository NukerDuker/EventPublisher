package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"petproject.ru/actionPublisher/models"
	"petproject.ru/actionPublisher/services"
)

type Handler interface {
	Handle(w http.ResponseWriter, r *http.Request)
}

type EventHandler struct {
	service services.EventService // было *services.EventService
}

type SuccessResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func NewEventHandler(service services.EventService) *EventHandler { // было *services.EventService
	return &EventHandler{service: service}
}

func (h *EventHandler) Handle(w http.ResponseWriter, r *http.Request) {
	log.Printf("Handle triggered")
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Only POST method allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	var req models.EventMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid JSON"}`, http.StatusBadRequest)
		return
	}
	if err := h.service.SaveToInboxDb(req); err != nil {
		http.Error(w, `{"error": "BD operation failed"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(SuccessResponse{Status: "ok", Message: "Message registered successfully"})
}
