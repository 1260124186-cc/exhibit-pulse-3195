package service

import "example.com/exhibit-pulse/internal/domain"

func (s *Service) record(rotationID string, kind domain.EventKind, message string) error {
	return s.repository.AppendEvent(domain.NewEvent(s.ids.Next("event"), rotationID, kind, message, s.clock.Now()))
}
