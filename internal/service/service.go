package service

import (
	"context"

	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/store"
)

type Service struct {
	repository store.Repository
	ids        *id.Generator
	clock      clock.Clock
}

func New(repository store.Repository, generator *id.Generator, currentClock clock.Clock) *Service {
	return &Service{repository: repository, ids: generator, clock: currentClock}
}

func (s *Service) requireActiveRequest(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
