package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCancellingRotationRefreshesPlanningViews(t *testing.T) {
	handler := newServer(t)
	request := func(method, path string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(method, path, nil))
		return response
	}
	if response := request(http.MethodGet, "/api/rotations/search?gallery_id=gallery-north"); response.Code != http.StatusOK {
		t.Fatalf("prime search=%d %s", response.Code, response.Body.String())
	}
	if response := request(http.MethodGet, "/api/galleries/gallery-north"); response.Code != http.StatusOK {
		t.Fatalf("prime overview=%d %s", response.Code, response.Body.String())
	}
	if response := request(http.MethodPost, "/api/rotations/rotation-demo-001/cancel"); response.Code != http.StatusOK {
		t.Fatalf("cancel=%d %s", response.Code, response.Body.String())
	}
	search := request(http.MethodGet, "/api/rotations/search?gallery_id=gallery-north")
	if search.Code != http.StatusOK {
		t.Fatalf("search=%d %s", search.Code, search.Body.String())
	}
	var searched struct {
		Rotations []struct {
			Status string `json:"status"`
		} `json:"rotations"`
	}
	if err := json.Unmarshal(search.Body.Bytes(), &searched); err != nil {
		t.Fatal(err)
	}
	if len(searched.Rotations) != 1 || searched.Rotations[0].Status != "cancelled" {
		t.Fatalf("search did not reflect cancellation: %s", search.Body.String())
	}
	overview := request(http.MethodGet, "/api/galleries/gallery-north")
	if overview.Code != http.StatusOK {
		t.Fatalf("overview=%d %s", overview.Code, overview.Body.String())
	}
	var viewed struct {
		Gallery struct {
			PlannedExhibits int `json:"planned_exhibits"`
		} `json:"gallery"`
	}
	if err := json.Unmarshal(overview.Body.Bytes(), &viewed); err != nil {
		t.Fatal(err)
	}
	if viewed.Gallery.PlannedExhibits != 0 {
		t.Fatalf("overview retained cancelled plan: %s", overview.Body.String())
	}
}
