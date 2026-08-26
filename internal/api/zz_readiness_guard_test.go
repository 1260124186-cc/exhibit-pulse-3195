package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func readinessRequest(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func requireReadinessStatus(t *testing.T, response *httptest.ResponseRecorder, want int) {
	t.Helper()
	if response.Code != want {
		t.Fatalf("expected %d, got %d: %s", want, response.Code, response.Body.String())
	}
}

func TestReadinessRejectsSuspendedAndUnsuitableGalleryPlans(t *testing.T) {
	suspended := newServer(t)
	requireReadinessStatus(t, readinessRequest(t, suspended, http.MethodPost, "/api/galleries/gallery-north/suspend", ""), http.StatusOK)
	preview := readinessRequest(t, suspended, http.MethodGet, "/api/rotations/rotation-demo-001/preview", "")
	requireReadinessStatus(t, preview, http.StatusOK)
	if !strings.Contains(preview.Body.String(), `"ready":false`) {
		t.Fatalf("suspended gallery reported ready: %s", preview.Body.String())
	}
	requireReadinessStatus(t, readinessRequest(t, suspended, http.MethodPost, "/api/rotations/rotation-demo-001/submit", ""), http.StatusOK)
	requireReadinessStatus(t, readinessRequest(t, suspended, http.MethodPost, "/api/rotations/rotation-demo-001/approve", `{"note":"请勿放行"}`), http.StatusConflict)

	conditions := newServer(t)
	registered := readinessRequest(t, conditions, http.MethodPost, "/api/exhibits", `{"title":"恒温手稿","collection":"修复室","care_level":"sensitive","ready":true}`)
	requireReadinessStatus(t, registered, http.StatusCreated)
	created := readinessRequest(t, conditions, http.MethodPost, "/api/rotations", `{"name":"庭院手稿计划","gallery_id":"gallery-courtyard","curator":"陈策展","starts_on":"2026-10-01T09:00:00Z","ends_on":"2026-10-12T09:00:00Z"}`)
	requireReadinessStatus(t, created, http.StatusCreated)
	added := readinessRequest(t, conditions, http.MethodPost, "/api/rotations/rotation-001/exhibits", `{"exhibit_id":"exhibit-001"}`)
	requireReadinessStatus(t, added, http.StatusConflict)
}
