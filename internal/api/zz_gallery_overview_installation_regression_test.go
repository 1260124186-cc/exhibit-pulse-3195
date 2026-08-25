package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func overviewRequest(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
func TestGalleryOverviewReflectsConfirmedInstallation(t *testing.T) {
	handler := newServer(t)
	rotation := "/api/rotations/rotation-demo-001"
	for _, step := range []struct{ path, body string }{{rotation + "/submit", ""}, {rotation + "/approve", `{"note":"ready"}`}, {rotation + "/publish", ""}} {
		if response := overviewRequest(t, handler, http.MethodPost, step.path, step.body); response.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", step.path, response.Code, response.Body.String())
		}
	}
	if response := overviewRequest(t, handler, http.MethodGet, "/api/galleries/gallery-north", ""); response.Code != http.StatusOK {
		t.Fatalf("initial overview: %d %s", response.Code, response.Body.String())
	}
	if response := overviewRequest(t, handler, http.MethodPost, rotation+"/installations", `{"exhibit_id":"exhibit-demo-001","installer":"现场组"}`); response.Code != http.StatusOK {
		t.Fatalf("installation: %d %s", response.Code, response.Body.String())
	}
	response := overviewRequest(t, handler, http.MethodGet, "/api/galleries/gallery-north", "")
	if response.Code != http.StatusOK {
		t.Fatalf("updated overview: %d %s", response.Code, response.Body.String())
	}
	var payload struct {
		Gallery struct {
			Installed int `json:"installed_exhibits"`
		} `json:"gallery"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Gallery.Installed != 1 {
		t.Fatalf("installed_exhibits=%d, want 1: %s", payload.Gallery.Installed, response.Body.String())
	}
}
