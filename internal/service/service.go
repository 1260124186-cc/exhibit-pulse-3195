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
