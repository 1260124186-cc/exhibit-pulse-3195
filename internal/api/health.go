package api

import "net/http"

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	respond(writer, http.StatusOK, envelope{"status": "ok", "service": "exhibit-pulse"})
}
func (s *Server) dashboard(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Cache-Control", "no-store")
	respond(writer, http.StatusOK, envelope{"dashboard": s.service.Dashboard()})
}
