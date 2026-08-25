package api

import (
	"example.com/exhibit-pulse/internal/service"
	"net/http"
)

type Server struct {
	service *service.Service
	mux     *http.ServeMux
}

func New(service *service.Service) *Server {
	server := &Server{service: service, mux: http.NewServeMux()}
	server.routes()
	return server
}
func (s *Server) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	s.mux.ServeHTTP(writer, request)
}
func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("GET /api/dashboard", s.dashboard)
	s.mux.HandleFunc("GET /api/analytics", s.analytics)
	s.mux.HandleFunc("GET /api/exhibits", s.listExhibits)
	s.mux.HandleFunc("GET /api/exhibits/search", s.searchExhibits)
	s.mux.HandleFunc("POST /api/exhibits", s.createExhibit)
	s.mux.HandleFunc("POST /api/exhibits/{id}/ready", s.markExhibitReady)
	s.mux.HandleFunc("POST /api/exhibits/{id}/rest", s.restExhibit)
	s.mux.HandleFunc("GET /api/galleries", s.listGalleries)
	s.mux.HandleFunc("GET /api/galleries/{id}", s.galleryOverview)
	s.mux.HandleFunc("GET /api/galleries/{id}/recommendations", s.recommendations)
	s.mux.HandleFunc("POST /api/galleries", s.createGallery)
	s.mux.HandleFunc("POST /api/galleries/{id}/suspend", s.suspendGallery)
	s.mux.HandleFunc("POST /api/galleries/{id}/reopen", s.reopenGallery)
	s.mux.HandleFunc("GET /api/rotations", s.listRotations)
	s.mux.HandleFunc("GET /api/rotations/search", s.searchRotations)
	s.mux.HandleFunc("POST /api/rotations", s.createRotation)
	s.mux.HandleFunc("GET /api/rotations/{id}", s.getRotation)
	s.mux.HandleFunc("POST /api/rotations/{id}/exhibits", s.addExhibit)
	s.mux.HandleFunc("DELETE /api/rotations/{id}/exhibits/{exhibitID}", s.removeExhibit)
	s.mux.HandleFunc("GET /api/rotations/{id}/preview", s.previewRotation)
	s.mux.HandleFunc("POST /api/rotations/{id}/reschedule", s.rescheduleRotation)
	s.mux.HandleFunc("POST /api/rotations/{id}/submit", s.submitRotation)
	s.mux.HandleFunc("POST /api/rotations/{id}/approve", s.approveRotation)
	s.mux.HandleFunc("POST /api/rotations/{id}/publish", s.publishRotation)
	s.mux.HandleFunc("POST /api/rotations/{id}/cancel", s.cancelRotation)
	s.mux.HandleFunc("POST /api/rotations/{id}/installations", s.confirmInstallation)
	s.mux.HandleFunc("GET /api/rotations/{id}/timeline", s.timeline)
}
