package service

import (
	"example.com/exhibit-pulse/internal/domain"
	"strings"
)

type Analytics struct {
	ExhibitStatuses  []domain.StatusCount      `json:"exhibit_statuses"`
	RotationStatuses []domain.StatusCount      `json:"rotation_statuses"`
	Progress         []domain.RotationProgress `json:"progress"`
}

func (s *Service) Analytics() Analytics {
	if s.analyticsCache != nil {
		return *s.analyticsCache
	}
	exhibits := s.repository.ListExhibits()
	rotations := s.repository.ListRotations()
	result := Analytics{ExhibitStatuses: domain.CountExhibitStatuses(exhibits), RotationStatuses: domain.CountRotationStatuses(rotations), Progress: make([]domain.RotationProgress, 0, len(rotations))}
	for _, rotation := range rotations {
		result.Progress = append(result.Progress, domain.BuildRotationProgress(rotation))
	}
	s.analyticsCache = &result
	return result
}
func (s *Service) RecommendForGallery(id string) ([]domain.Recommendation, error) {
	gallery, err := s.repository.GetGallery(strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	reserved := make(map[string]bool)
	for _, rotation := range s.repository.ListRotations() {
		if rotation.Status == domain.RotationCancelled || rotation.Status == domain.RotationCompleted {
			continue
		}
		for _, exhibitID := range rotation.ExhibitIDs {
			reserved[exhibitID] = true
		}
	}
	return domain.RecommendForGallery(gallery, s.repository.ListExhibits(), reserved), nil
}
