package service

import (
	"example.com/exhibit-pulse/internal/domain"
	"fmt"
	"strings"
)

type Dashboard struct {
	Exhibits  int `json:"exhibits"`
	Galleries int `json:"galleries"`
	Rotations int `json:"rotations"`
	Published int `json:"published"`
	Installed int `json:"installed"`
}

func (s *Service) ListExhibits() []domain.Exhibit   { return s.repository.ListExhibits() }
func (s *Service) ListGalleries() []domain.Gallery  { return s.repository.ListGalleries() }
func (s *Service) ListRotations() []domain.Rotation { return s.repository.ListRotations() }
func (s *Service) RotationSummary(id string) (domain.RotationSummary, error) {
	rotation, err := s.repository.GetRotation(strings.TrimSpace(id))
	if err != nil {
		return domain.RotationSummary{}, err
	}
	gallery, err := s.repository.GetGallery(rotation.GalleryID)
	if err != nil {
		return domain.RotationSummary{}, err
	}
	exhibits := make([]domain.Exhibit, 0, len(rotation.ExhibitIDs))
	for _, exhibitID := range rotation.ExhibitIDs {
		exhibit, getErr := s.repository.GetExhibit(exhibitID)
		if getErr != nil {
			return domain.RotationSummary{}, fmt.Errorf("rotation %s: %w", rotation.ID, getErr)
		}
		exhibits = append(exhibits, exhibit)
	}
	return domain.BuildSummary(rotation, gallery, exhibits), nil
}
func (s *Service) Timeline(id string) ([]domain.Event, error) {
	if _, err := s.repository.GetRotation(strings.TrimSpace(id)); err != nil {
		return nil, err
	}
	return s.repository.ListEvents(id), nil
}

// Dashboard caches an immutable-looking read model between requests.
func (s *Service) Dashboard() Dashboard {
	s.dashboardMu.RLock()
	if cached, ok := s.dashboardCache["global"]; ok {
		s.dashboardMu.RUnlock()
		return cached
	}
	s.dashboardMu.RUnlock()
	snapshot := s.repository.Snapshot()
	result := Dashboard{Exhibits: snapshot.ExhibitCount(), Galleries: snapshot.GalleryCount(), Rotations: snapshot.RotationCount()}
	for _, rotation := range snapshot.Rotations {
		if rotation.Status == domain.RotationPublished || rotation.Status == domain.RotationCompleted {
			result.Published++
		}
		result.Installed += len(rotation.InstalledExhibitIDs)
	}
	s.dashboardMu.Lock()
	s.dashboardCache["global"] = result
	s.dashboardMu.Unlock()
	return result
}
