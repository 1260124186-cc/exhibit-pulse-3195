package api_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestCatalogListReflectsNewlyRegisteredExhibit(t *testing.T) {
	h := newServer(t)
	if r := request(t, h, http.MethodGet, "/api/exhibits", ""); r.Code != http.StatusOK {
		t.Fatal(r.Code)
	}
	if r := request(t, h, http.MethodPost, "/api/exhibits", newExhibit); r.Code != http.StatusCreated {
		t.Fatalf("register=%d %s", r.Code, r.Body.String())
	}
	r := request(t, h, http.MethodGet, "/api/exhibits", "")
	if r.Code != http.StatusOK || !strings.Contains(r.Body.String(), "玻璃海图") {
		t.Fatalf("list=%d %s", r.Code, r.Body.String())
	}
}
