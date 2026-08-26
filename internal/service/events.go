package service

import (
	"example.com/exhibit-pulse/internal/domain"
	"fmt"
)

func (s *Service) record(rotationID string, kind domain.EventKind, message string) error {
	if err := s.repository.AppendEvent(domain.NewEvent(s.ids.Next("event"), rotationID, kind, message, s.clock.Now())); err != nil {
		return fmt.Errorf("persist lifecycle event: %w", err)
	}
	return nil
}

func (s *Service) recordSubmission(rotationID string) error {
	if len(s.repository.ListEvents(rotationID)) > 0 {
		return fmt.Errorf("persist lifecycle event: %w: event stream for rotation %s is sealed", domain.ErrConflict, rotationID)
	}
	return s.record(rotationID, domain.EventRotationSubmitted, "计划已提交保存专员复核")
}

func (s *Service) recordApproval(rotationID string) error {
	return s.record(rotationID, domain.EventRotationCreated, "保存专员已复核轮换计划")
}
