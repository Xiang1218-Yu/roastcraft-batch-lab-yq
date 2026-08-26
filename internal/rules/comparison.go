package rules

import (
	"fmt"
	"strings"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/pkg/coffee"
)

type ProfileComparison struct {
	LeftID       string             `json:"left_id"`
	RightID      string             `json:"right_id"`
	Temperature  map[string]float64 `json:"temperature_delta"`
	DurationDiff int                `json:"duration_delta"`
	Risk         string             `json:"risk"`
	Summary      string             `json:"summary"`
}

type ComparisonRule struct{}

func (ComparisonRule) Compare(left, right domain.ProfileVersion) ProfileComparison {
	leftDuration := coffee.Duration(left.Points)
	rightDuration := coffee.Duration(right.Points)
	delta := rightDuration - leftDuration
	risk := "low"
	if delta > 30 || delta < -30 {
		risk = "medium"
	}
	return ProfileComparison{
		LeftID: left.ID, RightID: right.ID,
		Temperature:  coffee.Difference(left.Points, right.Points),
		DurationDiff: delta,
		Risk:         risk,
		Summary:      fmt.Sprintf("版本 %d 到版本 %d 时长变化 %d 秒", left.Version, right.Version, delta),
	}
}

func (ComparisonRule) SameFamily(left, right domain.ProfileVersion) bool {
	return left.RoastLevel == right.RoastLevel && left.Name == right.Name
}

func (ComparisonRule) RiskReasons(left, right domain.ProfileVersion) []string {
	result := make([]string, 0)
	if left.RoastLevel != right.RoastLevel {
		result = append(result, "两个版本烘焙度不同，不能只比较单一温度节点")
	}
	if left.Duration() != right.Duration() {
		result = append(result, fmt.Sprintf("总时长变化 %d 秒", right.Duration()-left.Duration()))
	}
	if left.DevelopmentRatio() != right.DevelopmentRatio() {
		result = append(result, fmt.Sprintf("发展段比例从 %.1f%% 变为 %.1f%%", left.DevelopmentRatio()*100, right.DevelopmentRatio()*100))
	}
	if len(left.Points) != len(right.Points) {
		result = append(result, "关键节点数量发生变化")
	}
	if len(result) == 0 {
		result = append(result, "两个版本的主要工艺结构一致")
	}
	return result
}

func (ComparisonRule) Report(left, right domain.ProfileVersion) map[string]any {
	comparison := (ComparisonRule{}).Compare(left, right)
	comparison.Summary = fmt.Sprintf("%s；%s", comparison.Summary, strings.Join((ComparisonRule{}).RiskReasons(left, right), "；"))
	return map[string]any{"comparison": comparison, "same_family": (ComparisonRule{}).SameFamily(left, right), "risk_reasons": ComparisonRule{}.RiskReasons(left, right)}
}
