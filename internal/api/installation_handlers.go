package api

import (
	"net/http"
	"example.com/exhibit-pulse/internal/service"
)
func (s *Server) confirmInstallation(w http.ResponseWriter,r *http.Request){var v service.InstallationInput;if e:=decode(r,&v);e!=nil{respondError(w,e);return};x,e:=s.service.ConfirmInstallation(r.PathValue("id"),v);if e!=nil{respondError(w,e);return};respond(w,http.StatusOK,envelope{"rotation":x})}
func (s *Server) timeline(w http.ResponseWriter,r *http.Request){x,e:=s.service.Timeline(r.PathValue("id"));if e!=nil{respondError(w,e);return};respond(w,http.StatusOK,envelope{"events":x})}
