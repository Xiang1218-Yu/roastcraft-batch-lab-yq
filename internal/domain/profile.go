package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"roastcraft-batch-lab-yq/pkg/coffee"
)

type ProfileStatus string

const (
	ProfileDraft     ProfileStatus = "draft"
	ProfilePublished ProfileStatus = "published"
	ProfileRetired   ProfileStatus = "retired"
)

type ProfileVersion struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Version     int            `json:"version"`
	RoastLevel  string         `json:"roast_level"`
	Points      []coffee.Point `json:"points"`
	TargetLoss  [2]float64     `json:"target_loss"`
	Status      ProfileStatus  `json:"status"`
	ParentID    string         `json:"parent_id"`
	CreatedBy   string         `json:"created_by"`
	PublishedAt *time.Time     `json:"published_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

func (p ProfileVersion) Valid() error {
	if p.Name == "" || p.RoastLevel == "" {
		return fmt.Errorf("profile name and roast level are required")
	}
	if len(p.Points) < 4 {
		return fmt.Errorf("profile needs four process points")
	}
	if p.TargetLoss[0] < 0 || p.TargetLoss[1] <= p.TargetLoss[0] {
		return fmt.Errorf("profile target loss interval is invalid")
	}
	return nil
}

func (p *ProfileVersion) Publish(now time.Time) error {
	if err := p.Valid(); err != nil {
		return err
	}
	if p.Status != ProfileDraft {
		return fmt.Errorf("only draft profiles can be published")
	}
	p.Status = ProfilePublished
	p.PublishedAt = &now
	return nil
}

func (p ProfileVersion) IsImmutable() bool {
	return p.Status == ProfilePublished || p.Status == ProfileRetired
}

func (p ProfileVersion) Duration() int {
	return coffee.Duration(p.Points)
}

func (p ProfileVersion) DevelopmentRatio() float64 {
	return coffee.DevelopmentRatio(p.Points)
}

func (p ProfileVersion) PointStages() []string {
	stages := make([]string, 0, len(p.Points))
	for _, point := range coffee.SortPoints(p.Points) {
		stages = append(stages, point.Stage)
	}
	return stages
}

func (p ProfileVersion) TargetLossLabel() string {
	return fmt.Sprintf("%.1f%% - %.1f%%", p.TargetLoss[0], p.TargetLoss[1])
}

func (p ProfileVersion) ProcessFingerprint() string {
	parts := make([]string, 0, len(p.Points))
	for _, point := range coffee.SortPoints(p.Points) {
		parts = append(parts, fmt.Sprintf("%s:%d:%.1f", point.Stage, point.Seconds, point.Temp))
	}
	return strings.Join(parts, "|")
}

func (p ProfileVersion) SortedTemperatures() []float64 {
	points := coffee.SortPoints(p.Points)
	values := make([]float64, 0, len(points))
	for _, point := range points {
		values = append(values, point.Temp)
	}
	sort.Float64s(values)
	return values
}

func (p ProfileVersion) Explain() map[string]any {
	return map[string]any{
		"id": p.ID, "name": p.Name, "version": p.Version, "status": p.Status,
		"duration_seconds": p.Duration(), "development_ratio": p.DevelopmentRatio(),
		"target_loss": p.TargetLossLabel(), "stages": p.PointStages(),
		"immutable": p.IsImmutable(), "fingerprint": p.ProcessFingerprint(),
		"status_label": p.PublishedLabel(), "can_attach": p.CanAttachToBatch(),
		"revision": p.RevisionSummary(),
	}
}

func (p ProfileVersion) PublishedLabel() string {
	switch p.Status {
	case ProfileDraft:
		return "草稿"
	case ProfilePublished:
		return "已发布"
	case ProfileRetired:
		return "已退役"
	default:
		return string(p.Status)
	}
}

func (p ProfileVersion) CanAttachToBatch() bool {
	return p.Status == ProfilePublished
}

func (p ProfileVersion) RevisionSummary() string {
	if p.ParentID == "" {
		return fmt.Sprintf("%s v%d 是首个版本", p.Name, p.Version)
	}
	return fmt.Sprintf("%s v%d 基于 %s 修订", p.Name, p.Version, p.ParentID)
}
