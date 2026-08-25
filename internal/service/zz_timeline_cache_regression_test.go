package service

import (
	"testing"
	"time"

	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/domain"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/store"
)

func TestTimelineRefreshesAfterInstallation(t *testing.T) {
	repository := store.NewMemory()
	if err := store.LoadDemo(repository, time.Date(2026, 8, 24, 9, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("load demo: %v", err)
	}
	application := New(repository, id.NewGenerator(), clock.System{})
	rotation, err := application.SubmitRotation("rotation-demo-001")
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	rotation, err = application.ApproveRotation(rotation.ID, ReviewInput{Note: "ready"})
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if _, err = application.PublishRotation(rotation.ID); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if _, err = application.Timeline(rotation.ID); err != nil {
		t.Fatalf("prime timeline: %v", err)
	}
	if _, err = application.ConfirmInstallation(rotation.ID, InstallationInput{ExhibitID: "exhibit-demo-001", Installer: "现场组"}); err != nil {
		t.Fatalf("install: %v", err)
	}
	view, err := application.Timeline(rotation.ID)
	if err != nil {
		t.Fatalf("updated timeline: %v", err)
	}
	for _, event := range view.Events {
		if event.Kind == domain.EventInstallationConfirmed {
			return
		}
	}
	t.Fatal("installation event must be visible after confirmation")
}
