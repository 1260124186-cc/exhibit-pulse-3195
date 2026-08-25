package api_test

import (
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

func newServer(t *testing.T) http.Handler {
	t.Helper()
	r := store.NewMemory()
	if err := store.LoadDemo(r, time.Date(2026, 8, 25, 9, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	return api.New(service.New(r, id.NewGenerator(), clock.System{}))
}
func request(t *testing.T, h http.Handler, m, p, b string) *httptest.ResponseRecorder {
	t.Helper()
	q := httptest.NewRequest(m, p, strings.NewReader(b))
	if b != "" {
		q.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, q)
	return w
}

const newExhibit = `{"title":"玻璃海图","collection":"近代航海","care_level":"standard","tags":["新入藏"],"ready":true}`
