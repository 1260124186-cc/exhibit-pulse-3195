package domain

import (
	"strings"
	"time"
)

type ExhibitQuery struct {
	Text      string
	Status    ExhibitStatus
	CareLevel CareLevel
	Tag       string
}

func (query ExhibitQuery) Matches(exhibit Exhibit) bool {
	if query.Status != "" && exhibit.Status != query.Status {
		return false
	}
	if query.CareLevel != "" && exhibit.CareLevel != query.CareLevel {
		return false
	}
	if query.Text != "" && !containsText(exhibit.Title, query.Text) && !containsText(exhibit.Collection, query.Text) {
		return false
	}
	if query.Tag != "" && !hasTag(exhibit.Tags, query.Tag) {
		return false
	}
	return true
}

type RotationQuery struct {
	GalleryID string
	Status    RotationStatus
	ActiveOn  time.Time
	Curator   string
}

func (query RotationQuery) Matches(rotation Rotation) bool {
	if query.GalleryID != "" && rotation.GalleryID != query.GalleryID {
		return false
	}
	if query.Status != "" && rotation.Status != query.Status {
		return false
	}
	if query.Curator != "" && !containsText(rotation.Curator, query.Curator) {
		return false
	}
	if !query.ActiveOn.IsZero() && (query.ActiveOn.Before(rotation.StartsOn) || !query.ActiveOn.Before(rotation.EndsOn)) {
		return false
	}
	return true
}
func containsText(value, needle string) bool {
	return strings.Contains(strings.ToLower(strings.TrimSpace(value)), strings.ToLower(strings.TrimSpace(needle)))
}
func hasTag(tags []string, needle string) bool {
	for _, tag := range tags {
		if strings.EqualFold(strings.TrimSpace(tag), strings.TrimSpace(needle)) {
			return true
		}
	}
	return false
}
