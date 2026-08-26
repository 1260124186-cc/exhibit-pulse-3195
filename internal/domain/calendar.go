package domain

import (
	"fmt"
	"time"
)

type Window struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

func NewWindow(start, end time.Time) (Window, error) {
	start = start.UTC()
	end = end.UTC()
	if start.IsZero() || end.IsZero() || !end.After(start) {
		return Window{}, fmt.Errorf("%w: start must precede end", ErrValidation)
	}
	return Window{Start: start, End: end}, nil
}
func (w Window) Contains(point time.Time) bool {
	point = point.UTC()
	return !point.Before(w.Start) && point.Before(w.End)
}
func (w Window) Label() string {
	return w.Start.Format("2006-01-02") + " 至 " + w.End.Format("2006-01-02")
}
