package api_test

import (
	"net/http"
	"testing"
)

func TestSubmittingDraftUsesLiveRequestContext(t *testing.T) {
	h := newServer(t)
	response := request(t, h, http.MethodPost, "/api/rotations/rotation-demo-001/submit", "")
	if response.Code != http.StatusOK {
		t.Fatalf("submit=%d %s", response.Code, response.Body.String())
	}
}
