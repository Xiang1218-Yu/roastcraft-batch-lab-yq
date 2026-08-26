package coffee

import "math"

type ScoreCard struct {
	Aroma      float64 `json:"aroma"`
	Flavor     float64 `json:"flavor"`
	Acidity    float64 `json:"acidity"`
	Body       float64 `json:"body"`
	Aftertaste float64 `json:"aftertaste"`
	Sweetness  float64 `json:"sweetness"`
}

func (s ScoreCard) Values() []float64 {
	return []float64{s.Aroma, s.Flavor, s.Acidity, s.Body, s.Aftertaste, s.Sweetness}
}

func (s ScoreCard) Total() float64 {
	total := 0.0
	for _, value := range s.Values() {
		total += value
	}
	return math.Round(total*100) / 100
}

func Average(cards []ScoreCard) ScoreCard {
	if len(cards) == 0 {
		return ScoreCard{}
	}
	result := ScoreCard{}
	for _, card := range cards {
		result.Aroma += card.Aroma
		result.Flavor += card.Flavor
		result.Acidity += card.Acidity
		result.Body += card.Body
		result.Aftertaste += card.Aftertaste
		result.Sweetness += card.Sweetness
	}
	count := float64(len(cards))
	result.Aroma /= count
	result.Flavor /= count
	result.Acidity /= count
	result.Body /= count
	result.Aftertaste /= count
	result.Sweetness /= count
	return result
}

func Spread(cards []ScoreCard) float64 {
	if len(cards) < 2 {
		return 0
	}
	minimum, maximum := cards[0].Total(), cards[0].Total()
	for _, card := range cards[1:] {
		minimum = math.Min(minimum, card.Total())
		maximum = math.Max(maximum, card.Total())
	}
	return maximum - minimum
}

func DimensionNames() []string {
	return []string{"aroma", "flavor", "acidity", "body", "aftertaste", "sweetness"}
}

func DimensionValue(card ScoreCard, name string) float64 {
	switch name {
	case "aroma":
		return card.Aroma
	case "flavor":
		return card.Flavor
	case "acidity":
		return card.Acidity
	case "body":
		return card.Body
	case "aftertaste":
		return card.Aftertaste
	case "sweetness":
		return card.Sweetness
	default:
		return 0
	}
}

func HighestDimension(card ScoreCard) string {
	best, value := "", -1.0
	for _, name := range DimensionNames() {
		if current := DimensionValue(card, name); current > value {
			best, value = name, current
		}
	}
	return best
}

func LowestDimension(card ScoreCard) string {
	worst, value := "", 100.0
	for _, name := range DimensionNames() {
		if current := DimensionValue(card, name); current < value {
			worst, value = name, current
		}
	}
	return worst
}

func Compare(left, right ScoreCard) map[string]float64 {
	result := map[string]float64{}
	for _, name := range DimensionNames() {
		result[name] = DimensionValue(left, name) - DimensionValue(right, name)
	}
	return result
}
