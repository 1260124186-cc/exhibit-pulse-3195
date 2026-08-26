package store

import "example.com/exhibit-pulse/internal/domain"

type Snapshot struct {
	Exhibits  map[string]domain.Exhibit
	Galleries map[string]domain.Gallery
	Rotations map[string]domain.Rotation
	Events    []domain.Event
}

func (s Snapshot) ExhibitCount() int  { return len(s.Exhibits) }
func (s Snapshot) GalleryCount() int  { return len(s.Galleries) }
func (s Snapshot) RotationCount() int { return len(s.Rotations) }
