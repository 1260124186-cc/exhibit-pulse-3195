package service

import (
	"strings"

	"example.com/exhibit-pulse/internal/domain"
)

type GalleryOverview struct {
	Gallery           domain.Gallery    `json:"gallery"`
	PlannedExhibits   int               `json:"planned_exhibits"`
	InstalledExhibits int               `json:"installed_exhibits"`
	UpcomingRotations []domain.Rotation `json:"upcoming_rotations"`
}

type GalleryOverviewView struct {
	Overview GalleryOverview `json:"overview"`
	Cached   bool            `json:"cached"`
}

func cloneOverview(value GalleryOverview) GalleryOverview {
	value.UpcomingRotations = append([]domain.Rotation(nil), value.UpcomingRotations...)
	return value
}

func (s *Service) GalleryOverview(id string) (GalleryOverviewView, error) {
	galleryID := strings.TrimSpace(id)
	gallery, err := s.repository.GetGallery(galleryID)
	if err != nil {
		return GalleryOverviewView{}, err
	}
	s.overviewMu.RLock()
	cached, ok := s.overviewCache[gallery.ID]
	s.overviewMu.RUnlock()
	if ok {
		return GalleryOverviewView{Overview: cloneOverview(cached), Cached: true}, nil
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
	s.overviewMu.Lock()
	s.overviewCache[gallery.ID] = cloneOverview(overview)
	s.overviewMu.Unlock()
	return GalleryOverviewView{Overview: overview, Cached: false}, nil
}
