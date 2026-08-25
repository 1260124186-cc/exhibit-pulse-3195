package service

import "example.com/exhibit-pulse/internal/domain"

func (s *Service) invalidateRecommendations(galleryID string) {
	s.recommendationMu.Lock()
	delete(s.recommendationCache, galleryID)
	delete(s.availabilityCache, galleryID)
	s.recommendationMu.Unlock()
}
func (s *Service) cachedAvailability(galleryID string, current bool) bool {
	s.recommendationMu.Lock()
	defer s.recommendationMu.Unlock()
	if cached, ok := s.availabilityCache[galleryID]; ok {
		return cached
	}
	s.availabilityCache[galleryID] = current
	return current
}

func (s *Service) record(rotationID string, kind domain.EventKind, message string) error {
	return s.repository.AppendEvent(domain.NewEvent(s.ids.Next("event"), rotationID, kind, message, s.clock.Now()))
}
