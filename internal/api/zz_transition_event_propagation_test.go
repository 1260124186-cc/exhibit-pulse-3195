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

func transitionRequest(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" { request.Header.Set("Content-Type", "application/json") }
	response := httptest.NewRecorder(); handler.ServeHTTP(response, request); return response
}

func TestApprovalTransitionRecordsApprovedEvent(t *testing.T) {
	handler := newServer(t); rotation := "rotation-demo-001"
	if got := transitionRequest(handler, http.MethodPost, "/api/rotations/"+rotation+"/submit", ""); got.Code != http.StatusOK { t.Fatal(got.Body.String()) }
	if got := transitionRequest(handler, http.MethodPost, "/api/rotations/"+rotation+"/approve", `{"note":"ready"}`); got.Code != http.StatusOK { t.Fatalf("approval returned %d: %s", got.Code, got.Body.String()) }
	timeline := transitionRequest(handler, http.MethodGet, "/api/rotations/"+rotation+"/timeline", "")
	if !strings.Contains(timeline.Body.String(), "rotation_approved") { t.Fatalf("approval event missing: %s", timeline.Body.String()) }
}

func TestInstallationTransitionRecordsInstallationEvent(t *testing.T) {
	repository := store.NewMemory(); now := time.Date(2026, 8, 24, 9, 0, 0, 0, time.UTC)
	if err := store.LoadDemo(repository, now); err != nil { t.Fatal(err) }
	rotation, err := repository.GetRotation("rotation-demo-001"); if err != nil { t.Fatal(err) }
	if err = rotation.Submit(now); err != nil { t.Fatal(err) }; if err = rotation.Approve("ready", now); err != nil { t.Fatal(err) }; if err = rotation.Publish(now); err != nil { t.Fatal(err) }
	if err = repository.UpdateRotation(rotation); err != nil { t.Fatal(err) }
	handler := api.New(service.New(repository, id.NewGenerator(), clock.System{}))
	if got := transitionRequest(handler, http.MethodPost, "/api/rotations/rotation-demo-001/installations", `{"exhibit_id":"exhibit-demo-001","installer":"Chen"}`); got.Code != http.StatusOK { t.Fatalf("installation returned %d: %s", got.Code, got.Body.String()) }
	timeline := transitionRequest(handler, http.MethodGet, "/api/rotations/rotation-demo-001/timeline", "")
	if !strings.Contains(timeline.Body.String(), "installation_confirmed") { t.Fatalf("installation event missing: %s", timeline.Body.String()) }
}
