package domain

import (
	"fmt"
	"math"
	"strings"
	"time"
)

type Weight float64

func (w Weight) Valid() bool {
	return w > 0 && w < 100000
}

func (w Weight) LossFrom(out Weight) float64 {
	if w <= 0 {
		return 0
	}
	return math.Round((float64(w-out)/float64(w))*10000) / 100
}

type Temperature float64

func (t Temperature) Valid() bool {
	return t >= 0 && t <= 260
}

type Score float64

func (s Score) Valid() bool {
	return s >= 0 && s <= 10
}

type RestWindow struct {
	StartedAt time.Time `json:"started_at"`
	EndsAt    time.Time `json:"ends_at"`
}

func (r RestWindow) Ready(now time.Time) bool {
	return !r.EndsAt.IsZero() && !now.Before(r.EndsAt)
}

func NormalizeText(value string) string {
	return strings.TrimSpace(value)
}

func RequireText(value, field string) error {
	if NormalizeText(value) == "" {
		return fmt.Errorf("%s is required", field)
	}
	return nil
}

func (w Weight) Difference(other Weight) float64 {
	return float64(w - other)
}

func (w Weight) PercentageOf(total Weight) float64 {
	if total <= 0 {
		return 0
	}
	return float64(w) / float64(total) * 100
}

func (t Temperature) Difference(other Temperature) float64 {
	return float64(t - other)
}

func (s Score) Label() string {
	switch {
	case s >= 9:
		return "exceptional"
	case s >= 8:
		return "strong"
	case s >= 7:
		return "solid"
	case s >= 6:
		return "watch"
	default:
		return "low"
	}
}

func (r RestWindow) Remaining(now time.Time) time.Duration {
	if r.Ready(now) {
		return 0
	}
	return r.EndsAt.Sub(now)
}

func (r RestWindow) Summary(now time.Time) map[string]any {
	return map[string]any{
		"started_at":      r.StartedAt,
		"ends_at":         r.EndsAt,
		"ready":           r.Ready(now),
		"remaining_hours": r.Remaining(now).Hours(),
	}
}
