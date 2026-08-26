package service

import (
	"example.com/exhibit-pulse/internal/domain"
	"fmt"
	"strings"
)

type ReviewInput struct {
	Note string `json:"note"`
}

func (s *Service) ApproveRotation(rotationID string, input ReviewInput) (domain.Rotation, error) {
	rotation, err := s.repository.GetRotation(strings.TrimSpace(rotationID))
	if err != nil {
		return domain.Rotation{}, err
	}
	if err = s.verifyRotationReadiness(rotation); err != nil {
		return domain.Rotation{}, err
	}
	if err = rotation.Approve(input.Note, s.clock.Now()); err != nil {
		return domain.Rotation{}, err
	}
	if err = s.repository.UpdateRotation(rotation); err != nil {
		return domain.Rotation{}, err
	}
	if err = s.record(rotation.ID, domain.EventRotationApproved, "保存专员已复核轮换计划"); err != nil {
		return domain.Rotation{}, err
	}
	return rotation, nil
}
func (s *Service) PublishRotation(id string) (domain.Rotation, error) {
	x, e := s.repository.GetRotation(strings.TrimSpace(id))
	if e != nil {
		return domain.Rotation{}, e
	}
	if e = x.Publish(s.clock.Now()); e != nil {
		return domain.Rotation{}, e
	}
	if e = s.repository.UpdateRotation(x); e != nil {
		return domain.Rotation{}, e
	}
	if e = s.record(x.ID, domain.EventRotationPublished, "轮换计划已发布给现场团队"); e != nil {
		return domain.Rotation{}, e
	}
	return x, nil
}

func (s *Service) CancelRotation(id string) (domain.Rotation, error) {
	x, e := s.repository.GetRotation(strings.TrimSpace(id))
	if e != nil {
		return domain.Rotation{}, e
	}
	if e = x.Cancel(s.clock.Now()); e != nil {
		return domain.Rotation{}, e
	}
	if e = s.repository.UpdateRotation(x); e != nil {
		return domain.Rotation{}, e
	}
	s.invalidateRotationCaches(x)
	return x, nil
}

// invalidateRotationCaches drops stale cached views for a rotation that just
// changed state, so subsequent search reads and gallery overview reads reflect
// the latest persisted status instead of a pre-change snapshot.
func (s *Service) invalidateRotationCaches(rotation domain.Rotation) {
	s.rotationSearchCache = make(map[string][]domain.Rotation)
	delete(s.galleryOverviewCache, rotation.GalleryID)
}

func (s *Service) verifyRotationReadiness(rotation domain.Rotation) error {
	gallery, err := s.repository.GetGallery(rotation.GalleryID)
	if err != nil {
		return err
	}
	if !gallery.Active {
		return fmt.Errorf("%w: gallery %s is unavailable", domain.ErrConflict, gallery.ID)
	}
	for _, exhibitID := range rotation.ExhibitIDs {
		exhibit, getErr := s.repository.GetExhibit(exhibitID)
		if getErr != nil {
			return getErr
		}
		if exhibit.Status != domain.ExhibitReady {
			return fmt.Errorf("%w: exhibit %s must remain ready", domain.ErrConflict, exhibitID)
		}
		if conditionErr := gallery.CanHost(exhibit); conditionErr != nil {
			return conditionErr
		}
	}
	return nil
}
