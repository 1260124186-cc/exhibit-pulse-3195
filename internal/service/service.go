package service

import (
	"sync"

	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/store"
)

type Service struct {
	repository store.Repository
	ids        *id.Generator
	clock      clock.Clock

	overviewMu    sync.RWMutex
	overviewCache map[string]GalleryOverview
}

func New(repository store.Repository, generator *id.Generator, currentClock clock.Clock) *Service {
	return &Service{repository: repository, ids: generator, clock: currentClock, overviewCache: make(map[string]GalleryOverview)}
}
