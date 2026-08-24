package domain

import (
	"sort"
)

type Recommendation struct {
	ExhibitID string   `json:"exhibit_id"`
	Title     string   `json:"title"`
	Suitable  bool     `json:"suitable"`
	Reasons   []string `json:"reasons"`
}

func RecommendForGallery(gallery Gallery, exhibits []Exhibit, reserved map[string]bool) []Recommendation {
	result := make([]Recommendation, 0, len(exhibits))
	for _, exhibit := range exhibits {
		item := Recommendation{ExhibitID: exhibit.ID, Title: exhibit.Title, Suitable: true, Reasons: []string{}}
		if exhibit.Status != ExhibitReady {
			item.Suitable = false
			item.Reasons = append(item.Reasons, "展品当前不是可展出状态")
		}
		if reserved[exhibit.ID] {
			item.Suitable = false
			item.Reasons = append(item.Reasons, "展品已经被其他有效计划占用")
		}
		if err := gallery.CanHost(exhibit); err != nil {
			item.Suitable = false
			item.Reasons = append(item.Reasons, "展厅环境不满足保存级别")
		}
		if item.Suitable {
			item.Reasons = append(item.Reasons, "展品状态与展厅条件均满足")
		}
		sort.Strings(item.Reasons)
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Suitable != result[j].Suitable {
			return result[i].Suitable
		}
		return result[i].Title < result[j].Title
	})
	return result
}
