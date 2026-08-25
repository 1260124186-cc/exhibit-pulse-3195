package service

import "example.com/exhibit-pulse/internal/domain"

func cloneTimeline(events []domain.Event) []domain.Event {
	return append([]domain.Event(nil), events...)
}

func (s *Service) timelineFor(rotationID string) TimelineView {
	s.timelineMu.RLock()
	cached, ok := s.timelineCache[rotationID]
	s.timelineMu.RUnlock()
	if ok {
		return TimelineView{Events: cloneTimeline(cached), Cached: true}
	}

	events := s.repository.ListEvents(rotationID)
	s.timelineMu.Lock()
	s.timelineCache[rotationID] = cloneTimeline(events)
	s.timelineMu.Unlock()
	return TimelineView{Events: events, Cached: false}
}

func (s *Service) record(rotationID string, kind domain.EventKind, message string) (domain.Event, error) {
	event := domain.NewEvent(s.ids.Next("event"), rotationID, kind, message, s.clock.Now())
	if err := s.repository.AppendEvent(event); err != nil {
		return domain.Event{}, err
	}
	return event, nil
}
