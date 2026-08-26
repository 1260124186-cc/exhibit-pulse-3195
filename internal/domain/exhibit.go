package domain

import (
	"fmt"
	"strings"
	"time"
)

type ExhibitStatus string

const (
	ExhibitCataloged ExhibitStatus = "cataloged"
	ExhibitReady     ExhibitStatus = "ready"
	ExhibitInstalled ExhibitStatus = "installed"
	ExhibitResting   ExhibitStatus = "resting"
)

type CareLevel string

const (
	CareStandard   CareLevel = "standard"
	CareSensitive  CareLevel = "sensitive"
	CareControlled CareLevel = "controlled"
)

type Exhibit struct {
	ID               string        `json:"id"`
	Title            string        `json:"title"`
	Collection       string        `json:"collection"`
	CareLevel        CareLevel     `json:"care_level"`
	Status           ExhibitStatus `json:"status"`
	CurrentGalleryID string        `json:"current_gallery_id,omitempty"`
	Tags             []string      `json:"tags"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
}

func NewExhibit(id, title, collection string, care CareLevel, tags []string, now time.Time) (Exhibit, error) {
	title = strings.TrimSpace(title)
	collection = strings.TrimSpace(collection)
	if id == "" || title == "" || collection == "" {
		return Exhibit{}, fmt.Errorf("%w: exhibit id, title and collection are required", ErrValidation)
	}
	if !care.Valid() {
		return Exhibit{}, fmt.Errorf("%w: unknown care level", ErrValidation)
	}
	return Exhibit{ID: id, Title: title, Collection: collection, CareLevel: care, Status: ExhibitCataloged, Tags: compactTags(tags), CreatedAt: now.UTC(), UpdatedAt: now.UTC()}, nil
}

func (level CareLevel) Valid() bool {
	return level == CareStandard || level == CareSensitive || level == CareControlled
}

func (e *Exhibit) MarkReady(now time.Time) error {
	if e.Status != ExhibitCataloged && e.Status != ExhibitResting {
		return fmt.Errorf("%w: exhibit %s cannot become ready from %s", ErrForbiddenTransition, e.ID, e.Status)
	}
	e.Status = ExhibitReady
	e.CurrentGalleryID = ""
	e.UpdatedAt = now.UTC()
	return nil
}

func (e *Exhibit) Install(galleryID string, now time.Time) error {
	if e.Status != ExhibitReady {
		return fmt.Errorf("%w: exhibit %s is not ready", ErrForbiddenTransition, e.ID)
	}
	if strings.TrimSpace(galleryID) == "" {
		return fmt.Errorf("%w: gallery is required", ErrValidation)
	}
	e.Status = ExhibitInstalled
	e.CurrentGalleryID = galleryID
	e.UpdatedAt = now.UTC()
	return nil
}

func (e *Exhibit) Rest(now time.Time) error {
	if e.Status != ExhibitInstalled {
		return fmt.Errorf("%w: exhibit %s is not installed", ErrForbiddenTransition, e.ID)
	}
	e.Status = ExhibitResting
	e.CurrentGalleryID = ""
	e.UpdatedAt = now.UTC()
	return nil
}

func (e Exhibit) SuitableFor(profile ClimateProfile) bool {
	switch e.CareLevel {
	case CareStandard:
		return profile == ClimateOpen || profile == ClimateStable || profile == ClimateControlled
	case CareSensitive:
		return profile == ClimateOpen || profile == ClimateStable || profile == ClimateControlled
	case CareControlled:
		return profile == ClimateControlled
	default:
		return false
	}
}

func compactTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	result := make([]string, 0, len(tags))
	for _, tag := range tags {
		value := strings.TrimSpace(tag)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, value)
	}
	return result
}
