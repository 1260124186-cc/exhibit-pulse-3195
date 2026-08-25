package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type RotationStatus string

const (
	RotationDraft     RotationStatus = "draft"
	RotationSubmitted RotationStatus = "submitted"
	RotationApproved  RotationStatus = "approved"
	RotationPublished RotationStatus = "published"
	RotationCompleted RotationStatus = "completed"
	RotationCancelled RotationStatus = "cancelled"
)

type Rotation struct {
	ID                  string         `json:"id"`
	Name                string         `json:"name"`
	GalleryID           string         `json:"gallery_id"`
	Curator             string         `json:"curator"`
	StartsOn            time.Time      `json:"starts_on"`
	EndsOn              time.Time      `json:"ends_on"`
	Status              RotationStatus `json:"status"`
	ExhibitIDs          []string       `json:"exhibit_ids"`
	InstalledExhibitIDs []string       `json:"installed_exhibit_ids"`
	ReviewNote          string         `json:"review_note,omitempty"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
}

func NewRotation(id, name, galleryID, curator string, start, end time.Time, now time.Time) (Rotation, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(name) == "" || strings.TrimSpace(galleryID) == "" || strings.TrimSpace(curator) == "" {
		return Rotation{}, fmt.Errorf("%w: plan id, name, gallery and curator are required", ErrValidation)
	}
	if start.IsZero() || end.IsZero() || !end.After(start) {
		return Rotation{}, fmt.Errorf("%w: rotation window is invalid", ErrValidation)
	}
	return Rotation{ID: id, Name: strings.TrimSpace(name), GalleryID: galleryID, Curator: strings.TrimSpace(curator), StartsOn: start.UTC(), EndsOn: end.UTC(), Status: RotationDraft, ExhibitIDs: []string{}, InstalledExhibitIDs: []string{}, CreatedAt: now.UTC(), UpdatedAt: now.UTC()}, nil
}

func (r *Rotation) AddExhibit(exhibitID string, capacity int, now time.Time) error {
	if r.Status != RotationDraft {
		return fmt.Errorf("%w: only draft rotations can change exhibits", ErrForbiddenTransition)
	}
	if strings.TrimSpace(exhibitID) == "" {
		return fmt.Errorf("%w: exhibit is required", ErrValidation)
	}
	if r.HasExhibit(exhibitID) {
		return fmt.Errorf("%w: exhibit %s is already present", ErrConflict, exhibitID)
	}
	if len(r.ExhibitIDs) >= capacity {
		return fmt.Errorf("%w: gallery allows %d exhibits", ErrCapacity, capacity)
	}
	r.ExhibitIDs = append(r.ExhibitIDs, exhibitID)
	r.UpdatedAt = now.UTC()
	return nil
}

func (r *Rotation) RemoveExhibit(exhibitID string, now time.Time) error {
	if r.Status != RotationDraft {
		return fmt.Errorf("%w: only draft rotations can change exhibits", ErrForbiddenTransition)
	}
	index := -1
	for i, id := range r.ExhibitIDs {
		if id == exhibitID {
			index = i
			break
		}
	}
	if index < 0 {
		return fmt.Errorf("%w: exhibit %s is absent", ErrNotFound, exhibitID)
	}
	r.ExhibitIDs = append(r.ExhibitIDs[:index], r.ExhibitIDs[index+1:]...)
	r.UpdatedAt = now.UTC()
	return nil
}

func (r Rotation) HasExhibit(exhibitID string) bool {
	for _, id := range r.ExhibitIDs {
		if id == exhibitID {
			return true
		}
	}
	return false
}
func (r Rotation) IsInstalled(exhibitID string) bool {
	for _, id := range r.InstalledExhibitIDs {
		if id == exhibitID {
			return true
		}
	}
	return false
}

func (r *Rotation) Submit(now time.Time) error {
	if r.Status != RotationDraft {
		return fmt.Errorf("%w: only draft rotations may be submitted", ErrForbiddenTransition)
	}
	if len(r.ExhibitIDs) == 0 {
		return fmt.Errorf("%w: a rotation needs at least one exhibit", ErrValidation)
	}
	r.Status = RotationSubmitted
	r.UpdatedAt = now.UTC()
	return nil
}
func (r *Rotation) Approve(note string, now time.Time) error {
	if r.Status != RotationSubmitted {
		return fmt.Errorf("%w: only submitted rotations may be approved", ErrForbiddenTransition)
	}
	r.Status = RotationApproved
	r.ReviewNote = strings.TrimSpace(note)
	r.UpdatedAt = now.UTC()
	return nil
}
func (r *Rotation) Publish(now time.Time) error {
	if r.Status != RotationApproved {
		return fmt.Errorf("%w: only approved rotations may be published", ErrForbiddenTransition)
	}
	r.Status = RotationPublished
	r.UpdatedAt = now.UTC()
	return nil
}
func (r *Rotation) ConfirmInstallation(exhibitID string, now time.Time) error {
	if r.Status != RotationPublished {
		return fmt.Errorf("%w: installations require a published rotation", ErrForbiddenTransition)
	}
	if !r.HasExhibit(exhibitID) {
		return fmt.Errorf("%w: exhibit %s is not in this rotation", ErrNotFound, exhibitID)
	}
	if r.IsInstalled(exhibitID) {
		return fmt.Errorf("%w: exhibit %s is already installed", ErrConflict, exhibitID)
	}
	r.InstalledExhibitIDs = append(r.InstalledExhibitIDs, exhibitID)
	sort.Strings(r.InstalledExhibitIDs)
	if len(r.InstalledExhibitIDs) == len(r.ExhibitIDs) {
		r.Status = RotationCompleted
	}
	r.UpdatedAt = now.UTC()
	return nil
}
func (r *Rotation) Cancel(now time.Time) error {
	if r.Status == RotationPublished || r.Status == RotationCompleted {
		return fmt.Errorf("%w: live or completed rotations cannot be cancelled", ErrForbiddenTransition)
	}
	if r.Status == RotationCancelled {
		return fmt.Errorf("%w: rotation is already cancelled", ErrConflict)
	}
	r.Status = RotationCancelled
	r.UpdatedAt = now.UTC()
	return nil
}
