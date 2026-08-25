package domain

import (
	"sort"
	"strings"
)

type DefectSeverity string

const (
	SeverityLow    DefectSeverity = "low"
	SeverityMedium DefectSeverity = "medium"
	SeveritySevere DefectSeverity = "severe"
)

type DefectTag struct {
	Code        string         `json:"code"`
	Label       string         `json:"label"`
	Severity    DefectSeverity `json:"severity"`
	Observation string         `json:"observation"`
}

func (d DefectTag) IsSevere() bool {
	return d.Severity == SeveritySevere
}

func NormalizeDefects(defects []DefectTag) []DefectTag {
	result := make([]DefectTag, 0, len(defects))
	for _, defect := range defects {
		defect.Code = strings.ToLower(strings.TrimSpace(defect.Code))
		defect.Label = strings.TrimSpace(defect.Label)
		result = append(result, defect)
	}
	return result
}

func SeverityRank(value DefectSeverity) int {
	switch value {
	case SeveritySevere:
		return 3
	case SeverityMedium:
		return 2
	case SeverityLow:
		return 1
	default:
		return 0
	}
}

func SortDefects(defects []DefectTag) []DefectTag {
	result := NormalizeDefects(defects)
	sort.SliceStable(result, func(i, j int) bool {
		return SeverityRank(result[i].Severity) > SeverityRank(result[j].Severity)
	})
	return result
}

func DefectSummary(defects []DefectTag) map[string]any {
	summary := map[string]int{"total": 0, "low": 0, "medium": 0, "severe": 0}
	for _, defect := range defects {
		summary["total"]++
		summary[string(defect.Severity)]++
	}
	return map[string]any{"counts": summary, "ordered": SortDefects(defects)}
}
