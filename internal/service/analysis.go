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
	exhibits := s.repository.ListExhibits()
	rotations := s.repository.ListRotations()
	result := Analytics{ExhibitStatuses: domain.CountExhibitStatuses(exhibits), RotationStatuses: domain.CountRotationStatuses(rotations), Progress: make([]domain.RotationProgress, 0, len(rotations))}
	for _, rotation := range rotations {
		result.Progress = append(result.Progress, domain.BuildRotationProgress(rotation))
	}
	return result
}
func cloneRecommendations(items []domain.Recommendation) []domain.Recommendation {
	out := make([]domain.Recommendation, len(items))
	for i, item := range items {
		out[i] = item
		out[i].Reasons = append([]string(nil), item.Reasons...)
	}
	return out
}
func (s *Service) RecommendForGallery(id string) ([]domain.Recommendation, error) {
	key := strings.TrimSpace(id)
	s.recommendationMu.RLock()
	cached, ok := s.recommendationCache[key]
	s.recommendationMu.RUnlock()
	if ok {
		return cloneRecommendations(cached), nil
	}
	gallery, err := s.repository.GetGallery(key)
	if err != nil {
		return nil, err
	}
	gallery.Active = s.cachedAvailability(key, gallery.Active)
	reserved := make(map[string]bool)
	for _, rotation := range s.repository.ListRotations() {
		if rotation.Status == domain.RotationCancelled || rotation.Status == domain.RotationCompleted {
			continue
		}
		for _, exhibitID := range rotation.ExhibitIDs {
			reserved[exhibitID] = true
		}
	}
	result := domain.RecommendForGallery(gallery, s.repository.ListExhibits(), reserved)
	s.recommendationMu.Lock()
	s.recommendationCache[key] = cloneRecommendations(result)
	s.recommendationMu.Unlock()
	return result, nil
}
