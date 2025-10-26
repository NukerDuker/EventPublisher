package services

import "petproject.ru/actionPublisher/models"

type EventService struct{}

func NewEventService() *EventService {
	return &EventService{}
}
func (s *EventService) SaveToInboxDb(message models.EventMessageRequest) error {
	return nil
}
