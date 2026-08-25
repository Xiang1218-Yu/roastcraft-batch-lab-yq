package rules

import (
	"fmt"
	"math"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/pkg/coffee"
)

type CuppingGate struct {
	MinimumTasters int
	MaximumSpread  float64
}

func (g CuppingGate) Evaluate(session domain.CuppingSession) (bool, []string) {
	reasons := make([]string, 0)
	if session.UniqueTasters() < g.MinimumTasters {
		reasons = append(reasons, fmt.Sprintf("需要至少 %d 名不同杯测员", g.MinimumTasters))
	}
	cards := make([]coffee.ScoreCard, 0, len(session.Submissions))
	for _, submission := range session.Submissions {
		cards = append(cards, submission.Score)
	}
	if coffee.Spread(cards) > g.MaximumSpread {
		reasons = append(reasons, "杯测员总分差异过大，需要复核")
	}
	return len(reasons) == 0, reasons
}

func (g CuppingGate) Average(session domain.CuppingSession) coffee.ScoreCard {
	cards := make([]coffee.ScoreCard, 0, len(session.Submissions))
	for _, submission := range session.Submissions {
		cards = append(cards, submission.Score)
	}
	return coffee.Average(cards)
}

func (g CuppingGate) DimensionSpread(session domain.CuppingSession) map[string]float64 {
	result := map[string]float64{}
	if len(session.Submissions) < 2 {
		return result
	}
	for _, key := range []string{"aroma", "flavor", "acidity", "body", "aftertaste", "sweetness"} {
		values := make([]float64, 0, len(session.Submissions))
		for _, submission := range session.Submissions {
			values = append(values, dimension(submission.Score, key))
		}
		minimum, maximum := values[0], values[0]
		for _, value := range values[1:] {
			minimum = math.Min(minimum, value)
			maximum = math.Max(maximum, value)
		}
		result[key] = maximum - minimum
	}
	return result
}

func (g CuppingGate) Consensus(session domain.CuppingSession) string {
	spreads := g.DimensionSpread(session)
	if len(spreads) == 0 {
		return "no-consensus"
	}
	maximum := 0.0
	for _, spread := range spreads {
		if spread > maximum {
			maximum = spread
		}
	}
	if maximum > g.MaximumSpread/2 {
		return "needs-discussion"
	}
	return "aligned"
}

func dimension(score coffee.ScoreCard, key string) float64 {
	switch key {
	case "aroma":
		return score.Aroma
	case "flavor":
		return score.Flavor
	case "acidity":
		return score.Acidity
	case "body":
		return score.Body
	case "aftertaste":
		return score.Aftertaste
	case "sweetness":
		return score.Sweetness
	default:
		return 0
	}
}
