package domain

import "sort"

type StatusCount struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}
type RotationProgress struct {
	RotationID        string   `json:"rotation_id"`
	Total             int      `json:"total"`
	Installed         int      `json:"installed"`
	CompletionPercent int      `json:"completion_percent"`
	PendingExhibitIDs []string `json:"pending_exhibit_ids"`
}

func BuildRotationProgress(rotation Rotation) RotationProgress {
	progress := RotationProgress{RotationID: rotation.ID, Total: len(rotation.ExhibitIDs), Installed: len(rotation.InstalledExhibitIDs), PendingExhibitIDs: []string{}}
	if progress.Total > 0 {
		progress.CompletionPercent = (progress.Installed * 100) / progress.Total
	}
	for _, id := range rotation.ExhibitIDs {
		if !rotation.IsInstalled(id) {
			progress.PendingExhibitIDs = append(progress.PendingExhibitIDs, id)
		}
	}
	sort.Strings(progress.PendingExhibitIDs)
	return progress
}
func CountExhibitStatuses(exhibits []Exhibit) []StatusCount {
	counts := map[ExhibitStatus]int{}
	for _, exhibit := range exhibits {
		counts[exhibit.Status]++
	}
	result := make([]StatusCount, 0, len(counts))
	for status, count := range counts {
		result = append(result, StatusCount{Status: string(status), Count: count})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Status < result[j].Status })
	return result
}
func CountRotationStatuses(rotations []Rotation) []StatusCount {
	counts := map[RotationStatus]int{}
	for _, rotation := range rotations {
		counts[rotation.Status]++
	}
	result := make([]StatusCount, 0, len(counts))
	for status, count := range counts {
		result = append(result, StatusCount{Status: string(status), Count: count})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Status < result[j].Status })
	return result
}
