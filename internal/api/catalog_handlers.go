package api

import (
	"net/http"
	"example.com/exhibit-pulse/internal/service"
)

func (s *Server) listExhibits(w http.ResponseWriter,r *http.Request){respond(w,http.StatusOK,envelope{"exhibits":s.service.ListExhibits()})}
func (s *Server) createExhibit(w http.ResponseWriter,r *http.Request){var v service.RegisterExhibitInput;if e:=decode(r,&v);e!=nil{respondError(w,e);return};x,e:=s.service.RegisterExhibit(v);if e!=nil{respondError(w,e);return};respond(w,http.StatusCreated,envelope{"exhibit":x})}
func (s *Server) markExhibitReady(w http.ResponseWriter,r *http.Request){x,e:=s.service.MarkExhibitReady(r.PathValue("id"));if e!=nil{respondError(w,e);return};respond(w,http.StatusOK,envelope{"exhibit":x})}
func (s *Server) restExhibit(w http.ResponseWriter,r *http.Request){x,e:=s.service.RestExhibit(r.PathValue("id"));if e!=nil{respondError(w,e);return};respond(w,http.StatusOK,envelope{"exhibit":x})}
func (s *Server) listGalleries(w http.ResponseWriter,r *http.Request){respond(w,http.StatusOK,envelope{"galleries":s.service.ListGalleries()})}
func (s *Server) createGallery(w http.ResponseWriter,r *http.Request){var v service.RegisterGalleryInput;if e:=decode(r,&v);e!=nil{respondError(w,e);return};x,e:=s.service.RegisterGallery(v);if e!=nil{respondError(w,e);return};respond(w,http.StatusCreated,envelope{"gallery":x})}
func (s *Server) suspendGallery(w http.ResponseWriter,r *http.Request){x,e:=s.service.SuspendGallery(r.PathValue("id"));if e!=nil{respondError(w,e);return};respond(w,http.StatusOK,envelope{"gallery":x})}
func (s *Server) reopenGallery(w http.ResponseWriter,r *http.Request){x,e:=s.service.ReopenGallery(r.PathValue("id"));if e!=nil{respondError(w,e);return};respond(w,http.StatusOK,envelope{"gallery":x})}
