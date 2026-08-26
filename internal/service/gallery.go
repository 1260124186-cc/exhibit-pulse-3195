package service

import (
	"example.com/exhibit-pulse/internal/domain"
	"strings"
)

type GalleryOverview struct {
	Gallery           domain.Gallery    `json:"gallery"`
	PlannedExhibits   int               `json:"planned_exhibits"`
	InstalledExhibits int               `json:"installed_exhibits"`
	UpcomingRotations []domain.Rotation `json:"upcoming_rotations"`
}

func (s *Service) GalleryOverview(id string) (GalleryOverview, error) {
	key := strings.TrimSpace(id)
	if cached, ok := s.galleryOverviewCache[key]; ok {
		return cached, nil
	}
	gallery, err := s.repository.GetGallery(key)
	if err != nil {
		return GalleryOverview{}, err
	}
	overview := GalleryOverview{Gallery: gallery, UpcomingRotations: []domain.Rotation{}}
	for _, rotation := range s.repository.ListRotations() {
		if rotation.GalleryID != gallery.ID || rotation.Status == domain.RotationCancelled {
			continue
		}
		overview.PlannedExhibits += len(rotation.ExhibitIDs)
		overview.InstalledExhibits += len(rotation.InstalledExhibitIDs)
		if rotation.Status == domain.RotationDraft || rotation.Status == domain.RotationSubmitted || rotation.Status == domain.RotationApproved {
			overview.UpcomingRotations = append(overview.UpcomingRotations, rotation)
		}
	}
	s.galleryOverviewCache[key] = overview
	return overview, nil
}
