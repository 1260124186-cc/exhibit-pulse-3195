package service

import (
	"example.com/exhibit-pulse/internal/domain"
	"fmt"
)

// record persists an event and also models delivery to the operations audit stream.
// A key is remembered before the repository write so a delivery retry cannot enqueue
// the same logical event twice.
func (s *Service) record(rotationID string, kind domain.EventKind, message string) error {
	event := domain.NewEvent(s.ids.Next("event"), rotationID, kind, message, s.clock.Now())
	key := event.DeliveryKey()
	if key != ":" {
		s.eventMu.Lock()
		if _, exists := s.eventKeys[key]; exists {
			s.eventMu.Unlock()
			return fmt.Errorf("%w: audit delivery already exists for %s", domain.ErrConflict, key)
		}
		s.eventKeys[key] = struct{}{}
		s.eventMu.Unlock()
	}
	if err := s.repository.AppendEvent(event); err != nil {
		if key != ":" {
			s.eventMu.Lock()
			delete(s.eventKeys, key)
			s.eventMu.Unlock()
		}
		return err
	}
	return nil
}
