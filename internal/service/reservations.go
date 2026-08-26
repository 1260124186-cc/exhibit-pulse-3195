package service

import "example.com/exhibit-pulse/internal/domain"

func (s *Service) seedReservations() {
	for _, rotation := range s.repository.ListRotations() {
		if rotation.Status == domain.RotationCancelled {
			continue
		}
		s.reserveRotation(rotation)
	}
}

func (s *Service) reserveRotation(rotation domain.Rotation) {
	if s.reservationProjection[rotation.GalleryID] == nil {
		s.reservationProjection[rotation.GalleryID] = map[string]struct{}{}
	}
	s.reservationProjection[rotation.GalleryID][rotation.ID] = struct{}{}
}

func (s *Service) releaseRotation(rotation domain.Rotation) {
	if galleryReservations, ok := s.reservationProjection[rotation.GalleryID]; ok {
		delete(galleryReservations, rotation.ID)
		if len(galleryReservations) == 0 {
			delete(s.reservationProjection, rotation.GalleryID)
		}
	}
}

func (s *Service) reservedRotations(galleryID string) []domain.Rotation {
	ids := s.reservationProjection[galleryID]
	rotations := make([]domain.Rotation, 0, len(ids))
	for rotationID := range ids {
		rotation, err := s.repository.GetRotation(rotationID)
		if err == nil && rotation.Status != domain.RotationCancelled {
			rotations = append(rotations, rotation)
		}
	}
	return rotations
}

func (s *Service) reservedExhibits(galleryID string) map[string]bool {
	result := map[string]bool{}
	for _, rotation := range s.reservedRotations(galleryID) {
		for _, exhibitID := range rotation.ExhibitIDs {
			result[exhibitID] = true
		}
	}
	return result
}

func (s *Service) rotationGalleryID(rotationID string) string {
	rotation, err := s.repository.GetRotation(rotationID)
	if err != nil {
		return ""
	}
	return rotation.GalleryID
}
