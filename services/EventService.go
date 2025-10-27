package services

import "petproject.ru/actionPublisher/models"

type EventService interface {
	SaveToInboxDb(message models.EventMessageRequest) error
}
type EventServiceImpl struct{}

func NewEventService() *EventServiceImpl {
	return &EventServiceImpl{}
}

func (s *EventServiceImpl) SaveToInboxDb(message models.EventMessageRequest) error {
	return nil
}
