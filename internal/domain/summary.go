package domain

type RotationSummary struct {
	Rotation       Rotation  `json:"rotation"`
	Gallery        Gallery   `json:"gallery"`
	Exhibits       []Exhibit `json:"exhibits"`
	InstalledCount int       `json:"installed_count"`
	RemainingCount int       `json:"remaining_count"`
}

func BuildSummary(rotation Rotation, gallery Gallery, exhibits []Exhibit) RotationSummary {
	return RotationSummary{Rotation: rotation, Gallery: gallery, Exhibits: exhibits, InstalledCount: len(rotation.InstalledExhibitIDs), RemainingCount: len(rotation.ExhibitIDs) - len(rotation.InstalledExhibitIDs)}
}
