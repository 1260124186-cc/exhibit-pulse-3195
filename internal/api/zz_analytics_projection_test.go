package api_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestAnalyticsReflectsNewlyRegisteredExhibit(t *testing.T) {
	h := newServer(t)
	if r := request(t, h, http.MethodGet, "/api/analytics", ""); r.Code != http.StatusOK {
		t.Fatal(r.Code)
	}
	if r := request(t, h, http.MethodPost, "/api/exhibits", newExhibit); r.Code != http.StatusCreated {
		t.Fatalf("register=%d %s", r.Code, r.Body.String())
	}
	r := request(t, h, http.MethodGet, "/api/analytics", "")
	if r.Code != http.StatusOK || !strings.Contains(r.Body.String(), `"count":4`) {
		t.Fatalf("analytics=%d %s", r.Code, r.Body.String())
	}
}
