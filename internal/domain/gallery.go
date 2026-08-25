package domain

import (
	"fmt"
	"strings"
	"time"
)

type ClimateProfile string

const (
	ClimateOpen       ClimateProfile = "open"
	ClimateStable     ClimateProfile = "stable"
	ClimateControlled ClimateProfile = "controlled"
)

type Gallery struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Wing      string         `json:"wing"`
	Capacity  int            `json:"capacity"`
	Climate   ClimateProfile `json:"climate"`
	Active    bool           `json:"active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

func NewGallery(id, name, wing string, capacity int, climate ClimateProfile, now time.Time) (Gallery, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(name) == "" || strings.TrimSpace(wing) == "" {
		return Gallery{}, fmt.Errorf("%w: gallery id, name and wing are required", ErrValidation)
	}
	if capacity < 1 || capacity > 200 {
		return Gallery{}, fmt.Errorf("%w: gallery capacity must be between 1 and 200", ErrValidation)
	}
	if !climate.Valid() {
		return Gallery{}, fmt.Errorf("%w: unknown climate profile", ErrValidation)
	}
	return Gallery{ID: id, Name: strings.TrimSpace(name), Wing: strings.TrimSpace(wing), Capacity: capacity, Climate: climate, Active: true, CreatedAt: now.UTC(), UpdatedAt: now.UTC()}, nil
}

func (profile ClimateProfile) Valid() bool {
	return profile == ClimateOpen || profile == ClimateStable || profile == ClimateControlled
}

func (g *Gallery) Suspend(now time.Time) error {
	if !g.Active {
		return fmt.Errorf("%w: gallery %s is already unavailable", ErrConflict, g.ID)
	}
	g.Active = false
	g.UpdatedAt = now.UTC()
	return nil
}

func (g *Gallery) Reopen(now time.Time) error {
	if g.Active {
		return fmt.Errorf("%w: gallery %s is already active", ErrConflict, g.ID)
	}
	g.Active = true
	g.UpdatedAt = now.UTC()
	return nil
}

func (g Gallery) CanHost(exhibit Exhibit) error {
	if !g.Active {
		return fmt.Errorf("%w: gallery %s is unavailable", ErrConflict, g.ID)
	}
	if !exhibit.SuitableFor(g.Climate) {
		return fmt.Errorf("%w: %s cannot be placed in %s", ErrConditionMismatch, exhibit.ID, g.ID)
	}
	return nil
}
