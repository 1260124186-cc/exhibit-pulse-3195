package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/exhibit-pulse/internal/api"
	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/service"
	"example.com/exhibit-pulse/internal/store"
)

func rescheduleHandler(t *testing.T) http.Handler {
	t.Helper()
	repository := store.NewMemory()
	if err := store.LoadDemo(repository, time.Date(2026, 8, 24, 9, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	return api.New(service.New(repository, id.NewGenerator(), clock.System{}))
}
func rescheduleRequest(t *testing.T, handler http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/rotations/rotation-demo-001/reschedule", bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
func TestRescheduleRetryReturnsSuccessAndPersistsLatestWindow(t *testing.T) {
	handler := rescheduleHandler(t)
	for _, body := range []string{`{"starts_on":"2026-10-01T09:00:00Z","ends_on":"2026-10-20T09:00:00Z"}`, `{"starts_on":"2026-10-22T09:00:00Z","ends_on":"2026-11-10T09:00:00Z"}`} {
		response := rescheduleRequest(t, handler, body)
		if response.Code != http.StatusOK {
			t.Fatalf("reschedule returned %d: %s", response.Code, response.Body.String())
		}
	}
	request := httptest.NewRequest(http.MethodGet, "/api/rotations/rotation-demo-001", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("get rotation: %d %s", response.Code, response.Body.String())
	}
	var payload struct {
		Rotation struct {
			Rotation struct {
				StartsOn string `json:"starts_on"`
			} `json:"rotation"`
		} `json:"rotation"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Rotation.Rotation.StartsOn != "2026-10-22T09:00:00Z" {
		t.Fatalf("starts_on=%s, want latest retry window", payload.Rotation.Rotation.StartsOn)
	}
}
