package service

import (
	"example.com/exhibit-pulse/internal/domain"
	"fmt"
	"strings"
)

type InstallationInput struct {
	ExhibitID string `json:"exhibit_id"`
	Installer string `json:"installer"`
}

func (s *Service) ConfirmInstallation(rotationID string, input InstallationInput) (domain.Rotation, error) {
	rotation, err := s.repository.GetRotation(strings.TrimSpace(rotationID))
	if err != nil {
		return domain.Rotation{}, err
	}
	exhibit, err := s.repository.GetExhibit(strings.TrimSpace(input.ExhibitID))
	if err != nil {
		return domain.Rotation{}, err
	}
	if strings.TrimSpace(input.Installer) == "" {
		return domain.Rotation{}, fmt.Errorf("%w: installer is required", domain.ErrValidation)
	}
	if err = rotation.ConfirmInstallation(exhibit.ID, s.clock.Now()); err != nil {
		return domain.Rotation{}, err
	}
	if err = exhibit.Install(rotation.GalleryID, s.clock.Now()); err != nil {
		return domain.Rotation{}, err
	}
	if err = s.repository.UpdateRotation(rotation); err != nil {
		return domain.Rotation{}, err
	}
	if err = s.repository.UpdateExhibit(exhibit); err != nil {
		return domain.Rotation{}, err
	}
	s.overviewMu.Lock()
	delete(s.overviewCache, rotation.GalleryID)
	s.overviewMu.Unlock()
	if _, err = s.record(rotation.ID, domain.EventInstallationConfirmed, fmt.Sprintf("%s 已确认安装展品 %s", strings.TrimSpace(input.Installer), exhibit.Title)); err != nil {
		return domain.Rotation{}, err
	}
	return rotation, nil
}
func (s *Service) RestExhibit(id string) (domain.Exhibit, error) {
	x, e := s.repository.GetExhibit(strings.TrimSpace(id))
	if e != nil {
		return domain.Exhibit{}, e
	}
	if e = x.Rest(s.clock.Now()); e != nil {
		return domain.Exhibit{}, e
	}
	if e = s.repository.UpdateExhibit(x); e != nil {
		return domain.Exhibit{}, e
	}
	return x, nil
}
