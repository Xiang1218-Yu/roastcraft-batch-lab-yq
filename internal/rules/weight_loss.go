package rules

import (
	"fmt"
	"math"

	"roastcraft-batch-lab-yq/internal/domain"
)

type WeightLossRule struct {
	Intervals map[string][2]float64
}

func DefaultWeightLossRule() WeightLossRule {
	return WeightLossRule{Intervals: map[string][2]float64{
		"light":  {8, 14},
		"medium": {12, 18},
		"dark":   {16, 24},
	}}
}

func (r WeightLossRule) Evaluate(batch domain.RoastBatch) (float64, string, error) {
	loss := batch.WeightLoss()
	interval, ok := r.Intervals[batch.RoastLevel]
	if !ok {
		return loss, "unknown", fmt.Errorf("unsupported roast level %s", batch.RoastLevel)
	}
	if loss < interval[0] || loss > interval[1] {
		return loss, "out_of_range", nil
	}
	return loss, "within_range", nil
}

func (r WeightLossRule) Explain(batch domain.RoastBatch) string {
	loss, status, _ := r.Evaluate(batch)
	return fmt.Sprintf("失重率 %.2f%%，目标区间状态：%s", loss, status)
}

func (r WeightLossRule) Interval(level string) (float64, float64, bool) {
	interval, ok := r.Intervals[level]
	if !ok {
		return 0, 0, false
	}
	return interval[0], interval[1], true
}

func (r WeightLossRule) Distance(level string, loss float64) float64 {
	minimum, maximum, ok := r.Interval(level)
	if !ok {
		return math.Inf(1)
	}
	if loss < minimum {
		return minimum - loss
	}
	if loss > maximum {
		return loss - maximum
	}
	return 0
}

func (r WeightLossRule) Risk(level string, loss float64) string {
	distance := r.Distance(level, loss)
	switch {
	case math.IsInf(distance, 1):
		return "unknown"
	case distance >= 5:
		return "high"
	case distance > 0:
		return "medium"
	default:
		return "low"
	}
}

func (r WeightLossRule) Report(batch domain.RoastBatch) map[string]any {
	loss, status, err := r.Evaluate(batch)
	return map[string]any{
		"loss": loss, "status": status, "risk": r.Risk(batch.RoastLevel, loss),
		"distance": r.Distance(batch.RoastLevel, loss), "error": errorText(err),
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
