package service

import (
	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/store"
	"sync"
)

type Service struct {
	repository store.Repository
	ids        *id.Generator
	clock      clock.Clock
	eventMu    sync.Mutex
	eventKeys  map[string]struct{}
}

func New(repository store.Repository, generator *id.Generator, currentClock clock.Clock) *Service {
	return &Service{repository: repository, ids: generator, clock: currentClock, eventKeys: make(map[string]struct{})}
}
