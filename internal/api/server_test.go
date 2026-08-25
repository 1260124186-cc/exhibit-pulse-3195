package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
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
	if err := store.LoadDemo(repository, time.Date(2026, 8, 25, 9, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	return api.New(service.New(repository, id.NewGenerator(), clock.System{}))
}
func submittedServer(t *testing.T) http.Handler {
	t.Helper()
	repository := store.NewMemory()
	now := time.Date(2026, 8, 25, 9, 0, 0, 0, time.UTC)
	if err := store.LoadDemo(repository, now); err != nil {
		t.Fatal(err)
	}
	rotation, err := repository.GetRotation("rotation-demo-001")
	if err != nil {
		t.Fatal(err)
	}
	if err = rotation.Submit(now); err != nil {
		t.Fatal(err)
	}
	if err = repository.UpdateRotation(rotation); err != nil {
		t.Fatal(err)
	}
	return api.New(service.New(repository, id.NewGenerator(), clock.System{}))
}

func request(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	return response
}
