package service

import (
	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/domain"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/store"
)

type Service struct {
	repository     store.Repository
	ids            *id.Generator
	clock          clock.Clock
	catalogCache   []domain.Exhibit
	analyticsCache *Analytics
}

func New(repository store.Repository, generator *id.Generator, currentClock clock.Clock) *Service {
	return &Service{repository: repository, ids: generator, clock: currentClock}
}

// invalidateExhibitCaches drops the cached catalog and analytics snapshots so
// that subsequent reads reflect the latest persisted exhibit state. It is meant
// to be called after any write that mutates exhibit data, keeping the lazy
// caches fresh across requests instead of serving stale data until restart.
func (s *Service) invalidateExhibitCaches() {
	s.catalogCache = nil
	s.analyticsCache = nil
}
