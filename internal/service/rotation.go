package service

import (
	"fmt"
	"strings"
	"time"

	"example.com/exhibit-pulse/internal/domain"
)

type CreateRotationInput struct {
	Name      string    `json:"name"`
	GalleryID string    `json:"gallery_id"`
	Curator   string    `json:"curator"`
	StartsOn  time.Time `json:"starts_on"`
	EndsOn    time.Time `json:"ends_on"`
}

func (s *Service) CreateRotation(input CreateRotationInput) (domain.Rotation, error) {
	gallery, err := s.repository.GetGallery(strings.TrimSpace(input.GalleryID))
	if err != nil {
		return domain.Rotation{}, err
	}
	if !gallery.Active {
		return domain.Rotation{}, fmt.Errorf("%w: gallery %s is unavailable", domain.ErrConflict, gallery.ID)
	}
	rotation, err := domain.NewRotation(s.ids.Next("rotation"), input.Name, gallery.ID, input.Curator, input.StartsOn, input.EndsOn, s.clock.Now())
	if err != nil {
		return domain.Rotation{}, err
	}
	if err = s.ensureWindowAvailable(rotation); err != nil {
		return domain.Rotation{}, err
	}
	if err = s.repository.CreateRotation(rotation); err != nil {
		return domain.Rotation{}, err
	}
	s.overviewMu.Lock()
	delete(s.overviewCache, gallery.ID)
	s.overviewMu.Unlock()
	if _, err = s.record(rotation.ID, domain.EventRotationCreated, fmt.Sprintf("已创建轮换计划 %s", rotation.Name)); err != nil {
		return domain.Rotation{}, err
	}
	return rotation, nil
}

func (s *Service) AddExhibit(rotationID, exhibitID string) (domain.Rotation, error) {
	rotation, err := s.repository.GetRotation(strings.TrimSpace(rotationID))
	if err != nil {
		return domain.Rotation{}, err
	}
	exhibit, err := s.repository.GetExhibit(strings.TrimSpace(exhibitID))
	if err != nil {
		return domain.Rotation{}, err
	}
	gallery, err := s.repository.GetGallery(rotation.GalleryID)
	if err != nil {
		return domain.Rotation{}, err
	}
	if exhibit.Status != domain.ExhibitReady {
		return domain.Rotation{}, fmt.Errorf("%w: exhibit %s is not ready", domain.ErrConflict, exhibit.ID)
	}
	if err = gallery.CanHost(exhibit); err != nil {
		return domain.Rotation{}, err
	}
	if err = s.ensureExhibitAvailable(exhibit.ID, rotation.ID); err != nil {
		return domain.Rotation{}, err
	}
	if err = rotation.AddExhibit(exhibit.ID, gallery.Capacity, s.clock.Now()); err != nil {
		return domain.Rotation{}, err
	}
	if err = s.repository.UpdateRotation(rotation); err != nil {
		return domain.Rotation{}, err
	}
	s.overviewMu.Lock()
	delete(s.overviewCache, gallery.ID)
	s.overviewMu.Unlock()
	if _, err = s.record(rotation.ID, domain.EventExhibitAdded, fmt.Sprintf("已将展品 %s 加入计划", exhibit.Title)); err != nil {
		return domain.Rotation{}, err
	}
	return rotation, nil
}

func (s *Service) RemoveExhibit(rotationID, exhibitID string) (domain.Rotation, error) {
	rotation, err := s.repository.GetRotation(strings.TrimSpace(rotationID))
	if err != nil {
		return domain.Rotation{}, err
	}
	if err = rotation.RemoveExhibit(strings.TrimSpace(exhibitID), s.clock.Now()); err != nil {
		return domain.Rotation{}, err
	}
	if err = s.repository.UpdateRotation(rotation); err != nil {
		return domain.Rotation{}, err
	}
	s.overviewMu.Lock()
	delete(s.overviewCache, rotation.GalleryID)
	s.overviewMu.Unlock()
	if _, err = s.record(rotation.ID, domain.EventExhibitAdded, "已从计划移除展品"); err != nil {
		return domain.Rotation{}, err
	}
	return rotation, nil
}
func (s *Service) SubmitRotation(id string) (domain.Rotation, error) {
	x, e := s.repository.GetRotation(strings.TrimSpace(id))
	if e != nil {
		return domain.Rotation{}, e
	}
	if e = x.Submit(s.clock.Now()); e != nil {
		return domain.Rotation{}, e
	}
	if e = s.repository.UpdateRotation(x); e != nil {
		return domain.Rotation{}, e
	}
	s.overviewMu.Lock()
	delete(s.overviewCache, x.GalleryID)
	s.overviewMu.Unlock()
	if _, e = s.record(x.ID, domain.EventRotationSubmitted, "计划已提交保存专员复核"); e != nil {
		return domain.Rotation{}, e
	}
	return x, nil
}

func (s *Service) ensureWindowAvailable(candidate domain.Rotation) error {
	for _, existing := range s.repository.ListRotations() {
		if existing.GalleryID != candidate.GalleryID || existing.Status == domain.RotationCancelled {
			continue
		}
		if candidate.StartsOn.Before(existing.EndsOn) && existing.StartsOn.Before(candidate.EndsOn) {
			return fmt.Errorf("%w: gallery %s already has an overlapping rotation", domain.ErrConflict, candidate.GalleryID)
		}
	}
	return nil
}
func (s *Service) ensureExhibitAvailable(exhibitID, rotationID string) error {
	for _, existing := range s.repository.ListRotations() {
		if existing.ID == rotationID || existing.Status == domain.RotationCancelled || existing.Status == domain.RotationCompleted {
			continue
		}
		if existing.HasExhibit(exhibitID) {
			return fmt.Errorf("%w: exhibit %s belongs to active plan %s", domain.ErrConflict, exhibitID, existing.ID)
		}
	}
	return nil
}
