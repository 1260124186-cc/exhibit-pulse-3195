package store

import "example.com/exhibit-pulse/internal/domain"

type Repository interface {
	CreateExhibit(domain.Exhibit) error
	UpdateExhibit(domain.Exhibit) error
	GetExhibit(string) (domain.Exhibit, error)
	ListExhibits() []domain.Exhibit
	CreateGallery(domain.Gallery) error
	UpdateGallery(domain.Gallery) error
	GetGallery(string) (domain.Gallery, error)
	ListGalleries() []domain.Gallery
	CreateRotation(domain.Rotation) error
	UpdateRotation(domain.Rotation) error
	GetRotation(string) (domain.Rotation, error)
	ListRotations() []domain.Rotation
	AppendEvent(domain.Event) error
	ListEvents(string) []domain.Event
	Snapshot() Snapshot
}
