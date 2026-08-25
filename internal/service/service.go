package service

import (
	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/domain"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/store"
	"sync"
)

type Service struct {
	repository          store.Repository
	ids                 *id.Generator
	clock               clock.Clock
	recommendationMu    sync.RWMutex
	recommendationCache map[string][]domain.Recommendation
	availabilityCache   map[string]bool
}

func New(repository store.Repository, generator *id.Generator, currentClock clock.Clock) *Service {
	return &Service{repository: repository, ids: generator, clock: currentClock, recommendationCache: make(map[string][]domain.Recommendation), availabilityCache: make(map[string]bool)}
}
