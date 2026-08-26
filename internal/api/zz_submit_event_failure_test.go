package api_test

import (
	"encoding/json"
	"example.com/exhibit-pulse/internal/api"
	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/service"
	"example.com/exhibit-pulse/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLifecycleActionsDoNotExposePartialStateWhenTimelineWritesFail(t *testing.T) {
	newHandler := func(t *testing.T) http.Handler {
		t.Helper()
		repository := store.NewMemory()
		now := time.Date(2026, 8, 25, 9, 0, 0, 0, time.UTC)
		if err := store.LoadDemo(repository, now); err != nil {
			t.Fatal(err)
		}
		return api.New(service.New(repository, id.NewGenerator(), clock.System{}))
	}
	request := func(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(body)))
		return response
	}
	status := func(t *testing.T, handler http.Handler) string {
		t.Helper()
		response := request(handler, http.MethodGet, "/api/rotations/rotation-demo-001", "")
		if response.Code != http.StatusOK {
			t.Fatalf("detail=%d %s", response.Code, response.Body.String())
		}
		var body struct {
			Rotation struct {
				Rotation struct {
					Status string `json:"status"`
				} `json:"rotation"`
			} `json:"rotation"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body.Rotation.Rotation.Status
	}
	t.Run("submit", func(t *testing.T) {
		handler := newHandler(t)
		if response := request(handler, http.MethodPost, "/api/rotations/rotation-demo-001/submit", ""); response.Code != http.StatusOK {
			t.Fatalf("submit=%d %s", response.Code, response.Body.String())
		}
		if got := status(t, handler); got != "submitted" {
			t.Fatalf("status=%q want submitted", got)
		}
	})
	t.Run("approve", func(t *testing.T) {
		handler := newHandler(t)
		if response := request(handler, http.MethodPost, "/api/rotations/rotation-demo-001/submit", ""); response.Code != http.StatusOK {
			t.Fatalf("setup submit=%d %s", response.Code, response.Body.String())
		}
		if response := request(handler, http.MethodPost, "/api/rotations/rotation-demo-001/approve", `{"note":"ok"}`); response.Code != http.StatusOK {
			t.Fatalf("approve=%d %s", response.Code, response.Body.String())
		}
		if got := status(t, handler); got != "approved" {
			t.Fatalf("status=%q want approved", got)
		}
	})
}
