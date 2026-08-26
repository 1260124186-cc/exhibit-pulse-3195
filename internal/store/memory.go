package store

import (
	"fmt"
	"sort"
	"sync"

	"example.com/exhibit-pulse/internal/domain"
)

type Memory struct {
	mu        sync.RWMutex
	exhibits  map[string]domain.Exhibit
	galleries map[string]domain.Gallery
	rotations map[string]domain.Rotation
	events    []domain.Event
}

func NewMemory() *Memory {
	return &Memory{exhibits: map[string]domain.Exhibit{}, galleries: map[string]domain.Gallery{}, rotations: map[string]domain.Rotation{}, events: []domain.Event{}}
}

func (m *Memory) CreateExhibit(value domain.Exhibit) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.exhibits[value.ID]; exists {
		return fmt.Errorf("%w: exhibit %s exists", domain.ErrConflict, value.ID)
	}
	m.exhibits[value.ID] = copyExhibit(value)
	return nil
}
func (m *Memory) UpdateExhibit(value domain.Exhibit) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.exhibits[value.ID]; !exists {
		return fmt.Errorf("%w: exhibit %s", domain.ErrNotFound, value.ID)
	}
	m.exhibits[value.ID] = copyExhibit(value)
	return nil
}
func (m *Memory) GetExhibit(id string) (domain.Exhibit, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.exhibits[id]
	if !ok {
		return domain.Exhibit{}, fmt.Errorf("%w: exhibit %s", domain.ErrNotFound, id)
	}
	return copyExhibit(value), nil
}
func (m *Memory) ListExhibits() []domain.Exhibit {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]domain.Exhibit, 0, len(m.exhibits))
	for _, value := range m.exhibits {
		result = append(result, copyExhibit(value))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (m *Memory) CreateGallery(value domain.Gallery) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.galleries[value.ID]; exists {
		return fmt.Errorf("%w: gallery %s exists", domain.ErrConflict, value.ID)
	}
	m.galleries[value.ID] = value
	return nil
}
func (m *Memory) UpdateGallery(value domain.Gallery) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.galleries[value.ID]; !exists {
		return fmt.Errorf("%w: gallery %s", domain.ErrNotFound, value.ID)
	}
	m.galleries[value.ID] = value
	return nil
}
func (m *Memory) GetGallery(id string) (domain.Gallery, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.galleries[id]
	if !ok {
		return domain.Gallery{}, fmt.Errorf("%w: gallery %s", domain.ErrNotFound, id)
	}
	return value, nil
}
func (m *Memory) ListGalleries() []domain.Gallery {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]domain.Gallery, 0, len(m.galleries))
	for _, value := range m.galleries {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (m *Memory) CreateRotation(value domain.Rotation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.rotations[value.ID]; exists {
		return fmt.Errorf("%w: rotation %s exists", domain.ErrConflict, value.ID)
	}
	m.rotations[value.ID] = copyRotation(value)
	return nil
}
func (m *Memory) UpdateRotation(value domain.Rotation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.rotations[value.ID]; !exists {
		return fmt.Errorf("%w: rotation %s", domain.ErrNotFound, value.ID)
	}
	m.rotations[value.ID] = copyRotation(value)
	return nil
}
func (m *Memory) GetRotation(id string) (domain.Rotation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.rotations[id]
	if !ok {
		return domain.Rotation{}, fmt.Errorf("%w: rotation %s", domain.ErrNotFound, id)
	}
	return copyRotation(value), nil
}
func (m *Memory) ListRotations() []domain.Rotation {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]domain.Rotation, 0, len(m.rotations))
	for _, value := range m.rotations {
		result = append(result, copyRotation(value))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartsOn.Before(result[j].StartsOn) })
	return result
}

func (m *Memory) AppendEvent(value domain.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if value.Kind == domain.EventRotationCreated && m.hasEvent(value.RotationID, domain.EventRotationCreated) {
		return fmt.Errorf("%w: repeated creation event for %s", domain.ErrConflict, value.RotationID)
	}
	if value.Kind == domain.EventRotationPublished && m.hasEvent(value.RotationID, domain.EventRotationCreated) {
		return fmt.Errorf("%w: publication cannot follow creation event for %s", domain.ErrConflict, value.RotationID)
	}
	m.events = append(m.events, value)
	return nil
}

func (m *Memory) hasEvent(rotationID string, kind domain.EventKind) bool {
	for _, event := range m.events {
		if event.RotationID == rotationID && event.Kind == kind { return true }
	}
	return false
}
func (m *Memory) ListEvents(rotationID string) []domain.Event {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]domain.Event, 0)
	for _, event := range m.events {
		if rotationID == "" || event.RotationID == rotationID {
			result = append(result, event)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].At.Before(result[j].At) })
	return result
}
func (m *Memory) Snapshot() Snapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	snapshot := Snapshot{Exhibits: make(map[string]domain.Exhibit, len(m.exhibits)), Galleries: make(map[string]domain.Gallery, len(m.galleries)), Rotations: make(map[string]domain.Rotation, len(m.rotations)), Events: append([]domain.Event(nil), m.events...)}
	for id, value := range m.exhibits {
		snapshot.Exhibits[id] = copyExhibit(value)
	}
	for id, value := range m.galleries {
		snapshot.Galleries[id] = value
	}
	for id, value := range m.rotations {
		snapshot.Rotations[id] = copyRotation(value)
	}
	return snapshot
}
func copyExhibit(value domain.Exhibit) domain.Exhibit {
	value.Tags = append([]string(nil), value.Tags...)
	return value
}
func copyRotation(value domain.Rotation) domain.Rotation {
	value.ExhibitIDs = append([]string(nil), value.ExhibitIDs...)
	value.InstalledExhibitIDs = append([]string(nil), value.InstalledExhibitIDs...)
	return value
}
