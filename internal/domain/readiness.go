package domain

import "sort"

type Readiness struct {
	Ready        bool     `json:"ready"`
	Reasons      []string `json:"reasons"`
	ExhibitCount int      `json:"exhibit_count"`
	Capacity     int      `json:"capacity"`
	Window       string   `json:"window"`
}

func EvaluateReadiness(rotation Rotation, gallery Gallery, exhibits []Exhibit) Readiness {
	result := Readiness{Ready: true, Reasons: []string{}, ExhibitCount: len(rotation.ExhibitIDs), Capacity: gallery.Capacity}
	if !gallery.Active {
		result.Ready = false
		result.Reasons = append(result.Reasons, "展厅 "+gallery.ID+" 暂停开放")
	}
	window, err := NewWindow(rotation.StartsOn, rotation.EndsOn)
	if err != nil {
		result.Ready = false
		result.Reasons = append(result.Reasons, "计划时间窗口无效")
	} else {
		result.Window = window.Label()
	}
	if len(rotation.ExhibitIDs) == 0 {
		result.Ready = false
		result.Reasons = append(result.Reasons, "计划尚未包含展品")
	}
	if len(rotation.ExhibitIDs) > gallery.Capacity {
		result.Ready = false
		result.Reasons = append(result.Reasons, "计划超出展厅容量")
	}
	for _, exhibit := range exhibits {
		if exhibit.Status != ExhibitReady {
			result.Ready = false
			result.Reasons = append(result.Reasons, "展品 "+exhibit.ID+" 尚不可展出")
		}
		if err := gallery.CanHost(exhibit); err != nil {
			result.Ready = false
			result.Reasons = append(result.Reasons, "展品 "+exhibit.ID+" 与展厅条件不匹配")
		}
	}
	sort.Strings(result.Reasons)
	return result
}
