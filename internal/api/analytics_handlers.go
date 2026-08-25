package api

import "net/http"

func (s *Server) analytics(w http.ResponseWriter, r *http.Request) {
	respond(w, http.StatusOK, envelope{"analytics": s.service.Analytics()})
}
func (s *Server) recommendations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	x, e := s.service.RecommendForGallery(r.PathValue("id"))
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, http.StatusOK, envelope{"recommendations": x})
}
