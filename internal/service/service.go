package service

import (
	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/store"
	"sync"
)

type Service struct {
	repository     store.Repository
	ids            *id.Generator
	clock          clock.Clock
	dashboardMu    sync.RWMutex
	dashboardCache map[string]Dashboard
}

func New(repository store.Repository, generator *id.Generator, currentClock clock.Clock) *Service {
	return &Service{repository: repository, ids: generator, clock: currentClock, dashboardCache: make(map[string]Dashboard)}
}

func (s *Service) invalidateDashboard() {
	s.dashboardMu.Lock()
	defer s.dashboardMu.Unlock()
	delete(s.dashboardCache, "global")
}

func (s *Service) noteDashboardPublication() {
	s.dashboardMu.Lock()
	defer s.dashboardMu.Unlock()
	s.dashboardCache["publication"] = Dashboard{}
}
