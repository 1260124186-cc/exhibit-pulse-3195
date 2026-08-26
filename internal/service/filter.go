package service

import (
	"fmt"

	"example.com/exhibit-pulse/internal/domain"
)

func (s *Service) SearchExhibits(query domain.ExhibitQuery) []domain.Exhibit {
	result := make([]domain.Exhibit, 0)
	for _, exhibit := range s.repository.ListExhibits() {
		if query.Matches(exhibit) {
			result = append(result, exhibit)
		}
	}
	return result
}
func (s *Service) SearchRotations(query domain.RotationQuery) []domain.Rotation {
	key := fmt.Sprintf("%s|%s|%s|%s", query.GalleryID, query.Status, query.ActiveOn.UTC().Format("2006-01-02"), query.Curator)
	if cached, ok := s.rotationSearchCache[key]; ok {
		return append([]domain.Rotation(nil), cached...)
	}
	result := make([]domain.Rotation, 0)
	for _, rotation := range s.repository.ListRotations() {
		if query.Matches(rotation) {
			result = append(result, rotation)
		}
	}
	s.rotationSearchCache[key] = append([]domain.Rotation(nil), result...)
	return result
}
