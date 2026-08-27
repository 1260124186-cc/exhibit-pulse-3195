package api

import (
	"encoding/json"
	"errors"
	"example.com/exhibit-pulse/internal/domain"
	"io"
	"net/http"
)

type envelope map[string]any
type errorResponse struct {
	Error string `json:"error"`
}

func decode(request *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if decoder.More() {
		return errors.New("request contains multiple JSON values")
	}
	return nil
}
func respond(writer http.ResponseWriter, status int, payload any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(payload)
}
func respondError(writer http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrValidation):
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrForbiddenTransition), errors.Is(err, domain.ErrCapacity), errors.Is(err, domain.ErrConditionMismatch):
		status = http.StatusConflict
	}
	respond(writer, status, errorResponse{Error: err.Error()})
}
