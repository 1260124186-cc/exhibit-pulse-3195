package service

import "example.com/exhibit-pulse/internal/domain"

func (s *Service) record(rotationID string, kind domain.EventKind, message string) (domain.Event, error) {
	event := domain.NewEvent(s.ids.Next("event"), rotationID, kind, message, s.clock.Now())
	if err := s.repository.AppendEvent(event); err != nil {
		return domain.Event{}, err
	}
	return event, nil
}
