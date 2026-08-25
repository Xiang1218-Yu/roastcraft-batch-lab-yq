package rules

import (
	"fmt"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/pkg/coffee"
)

type ProfileGate struct{}

func (ProfileGate) Validate(profile domain.ProfileVersion) error {
	if err := profile.Valid(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, point := range profile.Points {
		if !point.Valid() || seen[point.Stage] {
			return fmt.Errorf("profile contains invalid or duplicate point")
		}
		seen[point.Stage] = true
	}
	required := []string{"charge", "yellow", "first_crack", "drop"}
	for _, stage := range required {
		if !seen[stage] {
			return fmt.Errorf("profile is missing %s point", stage)
		}
	}
	return nil
}

func (g ProfileGate) Development(profile domain.ProfileVersion) float64 {
	return coffee.DevelopmentRatio(profile.Points)
}

func (g ProfileGate) Summary(profile domain.ProfileVersion) string {
	return fmt.Sprintf("曲线 %s v%d，发展段比例 %.1f%%", profile.Name, profile.Version, g.Development(profile)*100)
}

func (g ProfileGate) Risk(profile domain.ProfileVersion) string {
	ratio := g.Development(profile)
	switch {
	case ratio < 0.1:
		return "underdeveloped-risk"
	case ratio > 0.3:
		return "baked-risk"
	default:
		return "balanced"
	}
}

func (g ProfileGate) StageGaps(profile domain.ProfileVersion) []string {
	required := map[string]bool{"charge": false, "yellow": false, "first_crack": false, "drop": false}
	for _, point := range profile.Points {
		required[point.Stage] = true
	}
	result := make([]string, 0)
	for stage, present := range required {
		if !present {
			result = append(result, stage)
		}
	}
	return result
}

func (g ProfileGate) Report(profile domain.ProfileVersion) map[string]any {
	return map[string]any{
		"valid":             g.Validate(profile) == nil,
		"risk":              g.Risk(profile),
		"development_ratio": g.Development(profile),
		"stage_gaps":        g.StageGaps(profile),
		"summary":           g.Summary(profile),
	}
}
