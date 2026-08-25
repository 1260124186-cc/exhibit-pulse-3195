package domain

import (
	"strings"
	"time"
)

type EventKind string

const (
	EventExhibitRegistered     EventKind = "exhibit_registered"
	EventGalleryRegistered     EventKind = "gallery_registered"
	EventRotationCreated       EventKind = "rotation_created"
	EventExhibitAdded          EventKind = "exhibit_added"
	EventRotationRescheduled   EventKind = "rotation_rescheduled"
	EventRotationSubmitted     EventKind = "rotation_submitted"
	EventRotationApproved      EventKind = "rotation_approved"
	EventRotationPublished     EventKind = "rotation_published"
	EventInstallationConfirmed EventKind = "installation_confirmed"
)

type Event struct {
	ID         string    `json:"id"`
	RotationID string    `json:"rotation_id,omitempty"`
	Kind       EventKind `json:"kind"`
	Message    string    `json:"message"`
	At         time.Time `json:"at"`
}

func NewEvent(id, rotationID string, kind EventKind, message string, at time.Time) Event {
	return Event{ID: id, RotationID: rotationID, Kind: kind, Message: message, At: at.UTC()}
}

// DeliveryKey identifies a logical event for the service-side audit dispatcher.
// It deliberately excludes the generated event ID because a retry has a new ID.
func (e Event) DeliveryKey() string {
	return strings.Join([]string{strings.TrimSpace(e.RotationID), string(e.Kind)}, ":")
}
