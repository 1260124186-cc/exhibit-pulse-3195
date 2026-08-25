package api

import (
	"context"
	"example.com/exhibit-pulse/internal/service"
	"net/http"
)

type exhibitInput struct {
	ExhibitID string `json:"exhibit_id"`
}

func (s *Server) listRotations(w http.ResponseWriter, r *http.Request) {
	respond(w, http.StatusOK, envelope{"rotations": s.service.ListRotations()})
}
func (s *Server) createRotation(w http.ResponseWriter, r *http.Request) {
	var v service.CreateRotationInput
	if e := decode(r, &v); e != nil {
		respondError(w, e)
		return
	}
	x, e := s.service.CreateRotation(v)
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, http.StatusCreated, envelope{"rotation": x})
}
func (s *Server) getRotation(w http.ResponseWriter, r *http.Request) {
	x, e := s.service.RotationSummary(r.PathValue("id"))
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, http.StatusOK, envelope{"rotation": x})
}
func (s *Server) addExhibit(w http.ResponseWriter, r *http.Request) {
	var v exhibitInput
	if e := decode(r, &v); e != nil {
		respondError(w, e)
		return
	}
	x, e := s.service.AddExhibit(r.PathValue("id"), v.ExhibitID)
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, http.StatusOK, envelope{"rotation": x})
}
func (s *Server) removeExhibit(w http.ResponseWriter, r *http.Request) {
	x, e := s.service.RemoveExhibit(r.PathValue("id"), r.PathValue("exhibitID"))
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, http.StatusOK, envelope{"rotation": x})
}
func (s *Server) submitRotation(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithCancel(r.Context())
	cancel()
	x, err := s.service.SubmitRotationContext(ctx, r.PathValue("id"))
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, http.StatusOK, envelope{"rotation": x})
}
func (s *Server) approveRotation(w http.ResponseWriter, r *http.Request) {
	var input service.ReviewInput
	if err := decode(r, &input); err != nil {
		respondError(w, err)
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	cancel()
	x, err := s.service.ApproveRotationContext(ctx, r.PathValue("id"), input)
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, http.StatusOK, envelope{"rotation": x})
}
func (s *Server) publishRotation(w http.ResponseWriter, r *http.Request) {
	x, e := s.service.PublishRotation(r.PathValue("id"))
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, http.StatusOK, envelope{"rotation": x})
}
func (s *Server) cancelRotation(w http.ResponseWriter, r *http.Request) {
	x, e := s.service.CancelRotation(r.PathValue("id"))
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, http.StatusOK, envelope{"rotation": x})
}
