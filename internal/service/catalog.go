package service

import (
	"fmt"
	"strings"

	"example.com/exhibit-pulse/internal/domain"
)

type RegisterExhibitInput struct {
	Title      string           `json:"title"`
	Collection string           `json:"collection"`
	CareLevel  domain.CareLevel `json:"care_level"`
	Tags       []string         `json:"tags"`
	Ready      bool             `json:"ready"`
}
type RegisterGalleryInput struct {
	Name     string                `json:"name"`
	Wing     string                `json:"wing"`
	Capacity int                   `json:"capacity"`
	Climate  domain.ClimateProfile `json:"climate"`
}

func (s *Service) RegisterExhibit(input RegisterExhibitInput) (domain.Exhibit, error) {
	now := s.clock.Now()
	exhibit, err := domain.NewExhibit(s.ids.Next("exhibit"), input.Title, input.Collection, input.CareLevel, input.Tags, now)
	if err != nil {
		return domain.Exhibit{}, err
	}
	if input.Ready {
		if err = exhibit.MarkReady(now); err != nil {
			return domain.Exhibit{}, err
		}
	}
	if err = s.repository.CreateExhibit(exhibit); err != nil {
		return domain.Exhibit{}, err
	}
	if err = s.record("", domain.EventExhibitRegistered, fmt.Sprintf("已登记展品 %s", exhibit.Title)); err != nil {
		return domain.Exhibit{}, err
	}
	s.invalidateExhibitCaches()
	return exhibit, nil
}

func (s *Service) MarkExhibitReady(id string) (domain.Exhibit, error) {
	exhibit, err := s.repository.GetExhibit(strings.TrimSpace(id))
	if err != nil {
		return domain.Exhibit{}, err
	}
	if err = exhibit.MarkReady(s.clock.Now()); err != nil {
		return domain.Exhibit{}, err
	}
	if err = s.repository.UpdateExhibit(exhibit); err != nil {
		return domain.Exhibit{}, err
	}
	if err = s.record("", domain.EventExhibitRegistered, fmt.Sprintf("展品 %s 已可展出", exhibit.Title)); err != nil {
		return domain.Exhibit{}, err
	}
	s.invalidateExhibitCaches()
	return exhibit, nil
}

func (s *Service) RegisterGallery(input RegisterGalleryInput) (domain.Gallery, error) {
	gallery, err := domain.NewGallery(s.ids.Next("gallery"), input.Name, input.Wing, input.Capacity, input.Climate, s.clock.Now())
	if err != nil {
		return domain.Gallery{}, err
	}
	if err = s.repository.CreateGallery(gallery); err != nil {
		return domain.Gallery{}, err
	}
	if err = s.record("", domain.EventGalleryRegistered, fmt.Sprintf("已登记展厅 %s", gallery.Name)); err != nil {
		return domain.Gallery{}, err
	}
	return gallery, nil
}

func (s *Service) SuspendGallery(id string) (domain.Gallery, error) {
	g, e := s.repository.GetGallery(strings.TrimSpace(id))
	if e != nil {
		return domain.Gallery{}, e
	}
	if e = g.Suspend(s.clock.Now()); e != nil {
		return domain.Gallery{}, e
	}
	if e = s.repository.UpdateGallery(g); e != nil {
		return domain.Gallery{}, e
	}
	return g, nil
}

func (s *Service) ReopenGallery(id string) (domain.Gallery, error) {
	g, e := s.repository.GetGallery(strings.TrimSpace(id))
	if e != nil {
		return domain.Gallery{}, e
	}
	if e = g.Reopen(s.clock.Now()); e != nil {
		return domain.Gallery{}, e
	}
	if e = s.repository.UpdateGallery(g); e != nil {
		return domain.Gallery{}, e
	}
	return g, nil
}
