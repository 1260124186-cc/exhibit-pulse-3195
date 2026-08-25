package api_test

import (
	"net/http"
	"testing"
)

func TestApprovingSubmittedRotationUsesLiveRequestContext(t *testing.T) {
	h := submittedServer(t)
	response := request(t, h, http.MethodPost, "/api/rotations/rotation-demo-001/approve", `{"note":"保存条件已复核"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("approve=%d %s", response.Code, response.Body.String())
	}
}
