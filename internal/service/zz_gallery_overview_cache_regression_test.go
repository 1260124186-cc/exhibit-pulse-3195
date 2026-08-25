package service

import (
	"testing"
	"time"

	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/store"
)

func TestGalleryOverviewRefreshesAfterInstallation(t *testing.T) {
	repository := store.NewMemory()
	if err := store.LoadDemo(repository, time.Date(2026, 8, 24, 9, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	application := New(repository, id.NewGenerator(), clock.System{})
	rotation, err := application.SubmitRotation("rotation-demo-001")
	if err != nil {
		t.Fatal(err)
	}
	rotation, err = application.ApproveRotation(rotation.ID, ReviewInput{Note: "ready"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = application.PublishRotation(rotation.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = application.GalleryOverview("gallery-north"); err != nil {
		t.Fatal(err)
	}
	if _, err = application.ConfirmInstallation(rotation.ID, InstallationInput{ExhibitID: "exhibit-demo-001", Installer: "现场组"}); err != nil {
		t.Fatal(err)
	}
	view, err := application.GalleryOverview("gallery-north")
	if err != nil {
		t.Fatal(err)
	}
	if view.Overview.InstalledExhibits != 1 {
		t.Fatalf("installed=%d", view.Overview.InstalledExhibits)
	}
}
