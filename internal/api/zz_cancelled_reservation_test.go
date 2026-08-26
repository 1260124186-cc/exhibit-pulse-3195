package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func reservationRequest(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func requireReservationStatus(t *testing.T, response *httptest.ResponseRecorder, want int) {
	t.Helper()
	if response.Code != want {
		t.Fatalf("expected %d, got %d: %s", want, response.Code, response.Body.String())
	}
}

func cancelDemoRotation(t *testing.T, handler http.Handler) {
	t.Helper()
	requireReservationStatus(t, reservationRequest(t, handler, http.MethodPost, "/api/rotations/rotation-demo-001/cancel", ""), http.StatusOK)
}

func TestCancellingRotationReleasesOperationalReservations(t *testing.T) {
	first := newServer(t)
	cancelDemoRotation(t, first)
	overview := reservationRequest(t, first, http.MethodGet, "/api/galleries/gallery-north", "")
	requireReservationStatus(t, overview, http.StatusOK)
	if !strings.Contains(overview.Body.String(), `"planned_exhibits":0`) {
		t.Fatalf("cancelled rotation still occupies gallery overview: %s", overview.Body.String())
	}
	recommendations := reservationRequest(t, first, http.MethodGet, "/api/galleries/gallery-north/recommendations", "")
	requireReservationStatus(t, recommendations, http.StatusOK)
	if strings.Contains(recommendations.Body.String(), "展品已经被其他有效计划占用") {
		t.Fatalf("cancelled rotation still reserves exhibits: %s", recommendations.Body.String())
	}
	replacement := reservationRequest(t, first, http.MethodPost, "/api/rotations", `{"name":"撤销后的替补计划","gallery_id":"gallery-north","curator":"周策展","starts_on":"2026-08-26T09:00:00Z","ends_on":"2026-09-10T09:00:00Z"}`)
	requireReservationStatus(t, replacement, http.StatusCreated)

	second := newServer(t)
	cancelDemoRotation(t, second)
	later := reservationRequest(t, second, http.MethodPost, "/api/rotations", `{"name":"后续计划","gallery_id":"gallery-north","curator":"周策展","starts_on":"2026-10-01T09:00:00Z","ends_on":"2026-10-12T09:00:00Z"}`)
	requireReservationStatus(t, later, http.StatusCreated)
	requireReservationStatus(t, reservationRequest(t, second, http.MethodPost, "/api/rotations/rotation-001/exhibits", `{"exhibit_id":"exhibit-demo-001"}`), http.StatusOK)
	rescheduled := reservationRequest(t, second, http.MethodPost, "/api/rotations/rotation-001/reschedule", `{"starts_on":"2026-08-26T09:00:00Z","ends_on":"2026-09-10T09:00:00Z"}`)
	requireReservationStatus(t, rescheduled, http.StatusOK)
}
