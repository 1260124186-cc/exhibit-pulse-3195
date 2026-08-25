package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func doRequest(t *testing.T, handler http.Handler, method, path, payload string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewBufferString(payload))
	if payload != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestInstallationIsVisibleInRotationTimeline(t *testing.T) {
	handler := newServer(t)
	rotation := "/api/rotations/rotation-demo-001"
	for _, step := range []struct{ path, body string }{
		{rotation + "/submit", ""},
		{rotation + "/approve", `{"note":"ready"}`},
		{rotation + "/publish", ""},
	} {
		if response := doRequest(t, handler, http.MethodPost, step.path, step.body); response.Code != http.StatusOK {
			t.Fatalf("%s returned %d: %s", step.path, response.Code, response.Body.String())
		}
	}

	if response := doRequest(t, handler, http.MethodGet, rotation+"/timeline", ""); response.Code != http.StatusOK {
		t.Fatalf("initial timeline returned %d: %s", response.Code, response.Body.String())
	}
	if response := doRequest(t, handler, http.MethodPost, rotation+"/installations", `{"exhibit_id":"exhibit-demo-001","installer":"现场组"}`); response.Code != http.StatusOK {
		t.Fatalf("installation returned %d: %s", response.Code, response.Body.String())
	}

	response := doRequest(t, handler, http.MethodGet, rotation+"/timeline", "")
	if response.Code != http.StatusOK {
		t.Fatalf("updated timeline returned %d: %s", response.Code, response.Body.String())
	}
	var payload struct {
		Events []struct {
			Kind string `json:"kind"`
		} `json:"events"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode timeline: %v", err)
	}
	for _, event := range payload.Events {
		if event.Kind == "installation_confirmed" {
			return
		}
	}
	t.Fatalf("installation confirmation was missing from updated timeline: %s", response.Body.String())
}
