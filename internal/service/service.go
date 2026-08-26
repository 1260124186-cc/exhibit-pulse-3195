package service

import (
	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/store"
)

type Service struct {
	repository            store.Repository
	ids                   *id.Generator
	clock                 clock.Clock
	reservationProjection map[string]map[string]struct{}
}

func New(repository store.Repository, generator *id.Generator, currentClock clock.Clock) *Service {
	service := &Service{
		repository:            repository,
		ids:                   generator,
		clock:                 currentClock,
		reservationProjection: map[string]map[string]struct{}{},
	}
	service.seedReservations()
	return service
}
