package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"roastcraft-batch-lab-yq/pkg/coffee"
)

type CuppingStatus string

const (
	CuppingOpen      CuppingStatus = "open"
	CuppingReady     CuppingStatus = "ready"
	CuppingReview    CuppingStatus = "review"
	CuppingCompleted CuppingStatus = "completed"
)

type CuppingSession struct {
	ID          string              `json:"id"`
	BatchID     string              `json:"batch_id"`
	Status      CuppingStatus       `json:"status"`
	Submissions []CuppingSubmission `json:"submissions"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

type CuppingSubmission struct {
	ID          string           `json:"id"`
	SessionID   string           `json:"session_id"`
	Taster      string           `json:"taster"`
	Score       coffee.ScoreCard `json:"score"`
	Aromas      []string         `json:"aromas"`
	Defects     []DefectTag      `json:"defects"`
	Notes       string           `json:"notes"`
	SubmittedAt time.Time        `json:"submitted_at"`
}

func (s CuppingSession) HasTaster(taster string) bool {
	for _, item := range s.Submissions {
		if item.Taster == taster {
			return true
		}
	}
	return false
}

func (s CuppingSession) UniqueTasters() int {
	seen := map[string]bool{}
	for _, item := range s.Submissions {
		seen[item.Taster] = true
	}
	return len(seen)
}

func (s CuppingSession) TotalScore() float64 {
	if len(s.Submissions) == 0 {
		return 0
	}
	total := 0.0
	for _, item := range s.Submissions {
		total += item.Score.Total()
	}
	return total / float64(len(s.Submissions))
}

func (s CuppingSession) AllAromas() []string {
	seen := map[string]bool{}
	result := make([]string, 0)
	for _, item := range s.Submissions {
		for _, aroma := range item.Aromas {
			value := strings.TrimSpace(aroma)
			if value != "" && !seen[value] {
				seen[value] = true
				result = append(result, value)
			}
		}
	}
	sort.Strings(result)
	return result
}

func (s CuppingSession) Defects() []DefectTag {
	result := make([]DefectTag, 0)
	for _, item := range s.Submissions {
		result = append(result, item.Defects...)
	}
	return result
}

func (s CuppingSession) SevereDefects() []DefectTag {
	result := make([]DefectTag, 0)
	for _, item := range s.Defects() {
		if item.IsSevere() {
			result = append(result, item)
		}
	}
	return result
}

func (s CuppingSession) DimensionAverages() map[string]float64 {
	result := map[string]float64{}
	if len(s.Submissions) == 0 {
		return result
	}
	for _, item := range s.Submissions {
		result["aroma"] += item.Score.Aroma
		result["flavor"] += item.Score.Flavor
		result["acidity"] += item.Score.Acidity
		result["body"] += item.Score.Body
		result["aftertaste"] += item.Score.Aftertaste
		result["sweetness"] += item.Score.Sweetness
	}
	for key, value := range result {
		result[key] = value / float64(len(s.Submissions))
	}
	return result
}

func (s CuppingSession) ReadyForDecision() bool {
	return s.Status == CuppingReady || s.Status == CuppingReview || (s.Status == CuppingCompleted && len(s.Submissions) >= 2)
}

func (s *CuppingSession) MarkReview() {
	if len(s.Submissions) >= 2 {
		s.Status = CuppingReview
	}
}

func (s *CuppingSession) Complete() error {
	if !s.ReadyForDecision() {
		return fmt.Errorf("cupping session needs two tasters before completion")
	}
	s.Status = CuppingCompleted
	s.UpdatedAt = time.Now().UTC()
	return nil
}

func (s *CuppingSession) AddSubmission(item CuppingSubmission) error {
	if item.SessionID != s.ID {
		return fmt.Errorf("submission session mismatch")
	}
	if item.Taster == "" || s.HasTaster(item.Taster) {
		return fmt.Errorf("taster must be unique within a session")
	}
	for _, value := range item.Score.Values() {
		if value < 0 || value > 10 {
			return fmt.Errorf("cupping score must be between 0 and 10")
		}
	}
	s.Submissions = append(s.Submissions, item)
	if s.UniqueTasters() >= 2 {
		s.Status = CuppingReady
		s.MarkReview()
	}
	s.UpdatedAt = item.SubmittedAt
	return nil
}
