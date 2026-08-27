package api_test

import (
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

func newServer(t *testing.T) http.Handler {
	t.Helper()
	repository := store.NewMemory()
	if err := store.LoadDemo(repository, time.Date(2026, 8, 24, 9, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("load demo: %v", err)
	}
	return api.New(service.New(repository, id.NewGenerator(), clock.System{}))
}

func TestHealthAndDemoRotationAreAvailable(t *testing.T) {
	handler := newServer(t)
	for _, path := range []string{"/healthz", "/api/exhibits", "/api/rotations", "/api/rotations/rotation-demo-001"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d: %s", path, response.Code, response.Body.String())
		}
	}
}
