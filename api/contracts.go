package api

import (
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/pkg/coffee"
)

type CreateBatchRequest struct {
	Name        string  `json:"name"`
	Origin      string  `json:"origin"`
	Process     string  `json:"process"`
	RoastLevel  string  `json:"roast_level"`
	InputWeight float64 `json:"input_weight"`
	RestDays    int     `json:"rest_days"`
	ProfileID   string  `json:"profile_id"`
	Actor       string  `json:"actor"`
}

type CheckpointRequest struct {
	Stage       string  `json:"stage"`
	Seconds     int     `json:"seconds"`
	Temperature float64 `json:"temperature"`
	Rate        float64 `json:"rate_of_rise"`
	Weight      float64 `json:"weight"`
	Note        string  `json:"note"`
	Actor       string  `json:"actor"`
}

type CuppingRequest struct {
	Taster  string             `json:"taster"`
	Score   coffee.ScoreCard   `json:"score"`
	Aromas  []string           `json:"aromas"`
	Defects []domain.DefectTag `json:"defects"`
	Notes   string             `json:"notes"`
	Actor   string             `json:"actor"`
}

type ProfileRequest struct {
	Name       string         `json:"name"`
	RoastLevel string         `json:"roast_level"`
	Points     []coffee.Point `json:"points"`
	TargetLoss [2]float64     `json:"target_loss"`
	ParentID   string         `json:"parent_id"`
	Actor      string         `json:"actor"`
}

type DecisionRequest struct {
	Status string `json:"status"`
	Actor  string `json:"actor"`
}

type Envelope struct {
	Data      any       `json:"data,omitempty"`
	Error     *APIError `json:"error,omitempty"`
	Generated time.Time `json:"generated_at"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func ContractNames() []string {
	return []string{"batch", "checkpoint", "cupping", "profile", "decision", "envelope", "error"}
}
