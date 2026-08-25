package service

import "example.com/exhibit-pulse/internal/domain"

func (s *Service) record(rotationID string, kind domain.EventKind, message string) error {
	if err := s.repository.AppendEvent(domain.NewEvent(s.ids.Next("event"), rotationID, kind, message, s.clock.Now())); err != nil {
		return err
	}
	// Any lifecycle event can change dashboard counts. The cache is cleared here
	// so every writer shares the same invalidation point.
	s.invalidateDashboard()
	return nil
}
