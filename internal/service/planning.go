package service

import (
	"example.com/exhibit-pulse/internal/domain"
	"fmt"
	"strings"
	"time"
)

type RescheduleInput struct {
	StartsOn time.Time `json:"starts_on"`
	EndsOn   time.Time `json:"ends_on"`
}
type RotationPreview struct {
	Summary   domain.RotationSummary `json:"summary"`
	Readiness domain.Readiness       `json:"readiness"`
}

func (s *Service) PreviewRotation(id string) (RotationPreview, error) {
	summary, err := s.RotationSummary(strings.TrimSpace(id))
	if err != nil {
		return RotationPreview{}, err
	}
	return RotationPreview{Summary: summary, Readiness: domain.EvaluateReadiness(summary.Rotation, summary.Gallery, summary.Exhibits)}, nil
}
func (s *Service) RescheduleRotation(id string, input RescheduleInput) (domain.Rotation, error) {
	rotation, err := s.repository.GetRotation(strings.TrimSpace(id))
	if err != nil {
		return domain.Rotation{}, err
	}
	if rotation.Status != domain.RotationDraft {
		return domain.Rotation{}, fmt.Errorf("%w: only draft rotations can be rescheduled", domain.ErrForbiddenTransition)
	}
	window, err := domain.NewWindow(input.StartsOn, input.EndsOn)
	if err != nil {
		return domain.Rotation{}, err
	}
	candidate := rotation
	candidate.StartsOn = window.Start
	candidate.EndsOn = window.End
	if err = s.ensureWindowAvailableIgnoring(candidate, rotation.ID); err != nil {
		return domain.Rotation{}, err
	}
	rotation.StartsOn = window.Start
	rotation.EndsOn = window.End
	rotation.UpdatedAt = s.clock.Now()
	if err = s.repository.UpdateRotation(rotation); err != nil {
		return domain.Rotation{}, err
	}
	if err = s.repository.AppendEvent(domain.NewEvent(s.ids.Next("event"), rotation.ID, domain.EventRotationRescheduled, "已更新轮换计划时间窗口", s.clock.Now())); err != nil {
		return domain.Rotation{}, fmt.Errorf("reschedule persisted but audit dispatch failed: %w", err)
	}
	return rotation, nil
}
func (s *Service) ensureWindowAvailableIgnoring(candidate domain.Rotation, ignoredID string) error {
	for _, existing := range s.repository.ListRotations() {
		if existing.ID == ignoredID || existing.GalleryID != candidate.GalleryID || existing.Status == domain.RotationCancelled {
			continue
		}
		if candidate.StartsOn.Before(existing.EndsOn) && existing.StartsOn.Before(candidate.EndsOn) {
			return fmt.Errorf("%w: gallery %s already has an overlapping rotation", domain.ErrConflict, candidate.GalleryID)
		}
	}
	return nil
}
