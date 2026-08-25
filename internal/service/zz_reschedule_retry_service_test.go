package service

import (
	"testing"
	"time"
	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/store"
)

func TestRescheduleCanRecordMoreThanOneWindowChange(t *testing.T) {
	repository := store.NewMemory(); if err := store.LoadDemo(repository, time.Date(2026,8,24,9,0,0,0,time.UTC)); err != nil { t.Fatal(err) }
	application := New(repository, id.NewGenerator(), clock.System{})
	for _, input := range []RescheduleInput{{StartsOn: time.Date(2026,10,1,9,0,0,0,time.UTC), EndsOn: time.Date(2026,10,20,9,0,0,0,time.UTC)}, {StartsOn: time.Date(2026,10,22,9,0,0,0,time.UTC), EndsOn: time.Date(2026,11,10,9,0,0,0,time.UTC)}} {
		if _, err := application.RescheduleRotation("rotation-demo-001", input); err != nil { t.Fatalf("reschedule: %v", err) }
	}
}
