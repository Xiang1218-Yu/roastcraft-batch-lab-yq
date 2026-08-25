package service

import (
	"fmt"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/internal/rules"
	"roastcraft-batch-lab-yq/pkg/coffee"
	"roastcraft-batch-lab-yq/pkg/errors"
	"roastcraft-batch-lab-yq/pkg/ids"
)

type ProfileService struct {
	Repo    *repository.ProfileRepository
	Audits  *AuditService
	Gate    rules.ProfileGate
	Compare rules.ComparisonRule
	Now     func() time.Time
}

func (s ProfileService) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now().UTC()
}

func (s ProfileService) Create(name, roastLevel, actor string, points []coffee.Point, target [2]float64, parentID string) (domain.ProfileVersion, error) {
	version := 1
	if parentID != "" {
		parent, err := s.Repo.Get(parentID)
		if err != nil {
			return domain.ProfileVersion{}, err
		}
		version = parent.Version + 1
	}
	profile := domain.ProfileVersion{
		ID: ids.Version(), Name: name, RoastLevel: roastLevel, Version: version,
		Points: points, TargetLoss: target, Status: domain.ProfileDraft, ParentID: parentID,
		CreatedBy: actor, CreatedAt: s.now(),
	}
	if err := s.Gate.Validate(profile); err != nil {
		return profile, errors.New("profile_rejected", err.Error(), errors.ErrRule)
	}
	return s.Repo.Save(profile), nil
}

func (s ProfileService) List(name string) []domain.ProfileVersion {
	return s.Repo.List(name)
}

func (s ProfileService) Publish(id, actor string) (domain.ProfileVersion, error) {
	profile, err := s.Repo.Get(id)
	if err != nil {
		return profile, err
	}
	if profile.IsImmutable() {
		return profile, errors.New("profile_immutable", "已发布曲线不可原地修改", errors.ErrConflict)
	}
	if err := profile.Publish(s.now()); err != nil {
		return profile, errors.New("profile_publish_rejected", err.Error(), errors.ErrRule)
	}
	profile = s.Repo.Save(profile)
	s.Audits.Record("", "profile_published", actor, "", "", "roastcraft-1", map[string]string{"profile_id": id, "summary": s.Gate.Summary(profile)})
	return profile, nil
}

func (s ProfileService) CompareProfiles(leftID, rightID string) (rules.ProfileComparison, error) {
	left, err := s.Repo.Get(leftID)
	if err != nil {
		return rules.ProfileComparison{}, err
	}
	right, err := s.Repo.Get(rightID)
	if err != nil {
		return rules.ProfileComparison{}, err
	}
	comparison := s.Compare.Compare(left, right)
	comparison.Summary = fmt.Sprintf("%s；%s", comparison.Summary, s.Gate.Summary(right))
	return comparison, nil
}

func (s ProfileService) Explain(id string) (map[string]any, error) {
	profile, err := s.Repo.Get(id)
	if err != nil {
		return nil, err
	}
	value := profile.Explain()
	value["gate_summary"] = s.Gate.Summary(profile)
	value["target_loss_min"] = profile.TargetLoss[0]
	value["target_loss_max"] = profile.TargetLoss[1]
	value["sorted_temperatures"] = profile.SortedTemperatures()
	value["curve_report"] = coffee.CurveReport(profile.Points)
	value["first_crack_seconds"] = coffee.TimeAt(profile.Points, "first_crack")
	return value, nil
}

func (s ProfileService) CompareFamily(name, roastLevel string) []map[string]any {
	profiles := s.Repo.Family(name, roastLevel)
	result := make([]map[string]any, 0, len(profiles))
	for _, profile := range profiles {
		result = append(result, profile.Explain())
	}
	return result
}

func (s ProfileService) RetirementPlan(id, actor string) (domain.ProfileVersion, error) {
	profile, err := s.Repo.Get(id)
	if err != nil {
		return profile, err
	}
	if profile.Status != domain.ProfilePublished {
		return profile, errors.New("profile_not_published", "只有已发布曲线可以退役", errors.ErrRule)
	}
	profile.Status = domain.ProfileRetired
	profile = s.Repo.Save(profile)
	s.Audits.Record("", "profile_retired", actor, "", "", "roastcraft-1", map[string]string{"profile_id": id, "version": fmt.Sprint(profile.Version)})
	return profile, nil
}

func (s ProfileService) VersionDigest(name string) map[string]any {
	profiles := s.Repo.List(name)
	latest, latestErr := s.Repo.Latest(name)
	recent := s.Repo.CreatedAfter(s.now().Add(-30 * 24 * time.Hour))
	durations := make([]float64, 0, len(profiles))
	development := make([]float64, 0, len(profiles))
	statuses := map[domain.ProfileStatus]int{}
	for _, profile := range profiles {
		durations = append(durations, float64(profile.Duration()))
		development = append(development, profile.DevelopmentRatio())
		statuses[profile.Status]++
	}
	return map[string]any{
		"name":                name,
		"versions":            len(profiles),
		"recent_versions":     len(recent),
		"statuses":            statuses,
		"duration_summary":    coffee.Summary(durations),
		"development_summary": coffee.Summary(development),
		"duration_trend":      coffee.Trend(durations),
		"latest":              profileExplainOrEmpty([]domain.ProfileVersion{latest}),
		"latest_available":    latestErr == nil,
	}
}

func profileExplainOrEmpty(profiles []domain.ProfileVersion) map[string]any {
	if len(profiles) == 0 {
		return map[string]any{}
	}
	return profiles[0].Explain()
}
