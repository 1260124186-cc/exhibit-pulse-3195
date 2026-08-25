package api

import (
	"example.com/exhibit-pulse/internal/domain"
	"example.com/exhibit-pulse/internal/service"
	"net/http"
	"time"
)

func (s *Server) searchExhibits(w http.ResponseWriter, r *http.Request) {
	q := domain.ExhibitQuery{Text: r.URL.Query().Get("q"), Status: domain.ExhibitStatus(r.URL.Query().Get("status")), CareLevel: domain.CareLevel(r.URL.Query().Get("care_level")), Tag: r.URL.Query().Get("tag")}
	respond(w, http.StatusOK, envelope{"exhibits": s.service.SearchExhibits(q)})
}
func (s *Server) searchRotations(w http.ResponseWriter, r *http.Request) {
	q := domain.RotationQuery{GalleryID: r.URL.Query().Get("gallery_id"), Status: domain.RotationStatus(r.URL.Query().Get("status")), Curator: r.URL.Query().Get("curator")}
	if v := r.URL.Query().Get("active_on"); v != "" {
		x, e := time.Parse("2006-01-02", v)
		if e != nil {
			respondError(w, e)
			return
		}
		q.ActiveOn = x
	}
	respond(w, http.StatusOK, envelope{"rotations": s.service.SearchRotations(q)})
}
func (s *Server) previewRotation(w http.ResponseWriter, r *http.Request) {
	x, e := s.service.PreviewRotation(r.PathValue("id"))
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, http.StatusOK, envelope{"preview": x})
}
func (s *Server) rescheduleRotation(w http.ResponseWriter, r *http.Request) {
	var v service.RescheduleInput
	if e := decode(r, &v); e != nil {
		respondError(w, e)
		return
	}
	x, e := s.service.RescheduleRotation(r.PathValue("id"), v)
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, http.StatusOK, envelope{"rotation": x})
}
func (s *Server) galleryOverview(w http.ResponseWriter, r *http.Request) {
	x, e := s.service.GalleryOverview(r.PathValue("id"))
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, http.StatusOK, envelope{"gallery": x.Overview, "cached": x.Cached})
}
