package service

import "example.com/exhibit-pulse/internal/domain"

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
	result := make([]domain.Rotation, 0)
	for _, rotation := range s.repository.ListRotations() {
		if query.Matches(rotation) {
			result = append(result, rotation)
		}
	}
	return result
}
