package coffee

import "math"

func Mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	total := 0.0
	for _, value := range values {
		total += value
	}
	return math.Round(total/float64(len(values))*100) / 100
}

func Range(values []float64) (float64, float64) {
	if len(values) == 0 {
		return 0, 0
	}
	minimum, maximum := values[0], values[0]
	for _, value := range values[1:] {
		if value < minimum {
			minimum = value
		}
		if value > maximum {
			maximum = value
		}
	}
	return minimum, maximum
}

func Stability(values []float64) float64 {
	if len(values) < 2 {
		return 1
	}
	mean := Mean(values)
	deviation := 0.0
	for _, value := range values {
		deviation += math.Abs(value - mean)
	}
	return math.Max(0, 1-deviation/float64(len(values)*10))
}

func Trend(values []float64) string {
	if len(values) < 2 {
		return "insufficient"
	}
	delta := values[len(values)-1] - values[0]
	if delta > 1 {
		return "improving"
	}
	if delta < -1 {
		return "declining"
	}
	return "stable"
}

func Median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	copyValues := append([]float64(nil), values...)
	for index := 0; index < len(copyValues); index++ {
		for next := index + 1; next < len(copyValues); next++ {
			if copyValues[next] < copyValues[index] {
				copyValues[index], copyValues[next] = copyValues[next], copyValues[index]
			}
		}
	}
	middle := len(copyValues) / 2
	if len(copyValues)%2 == 1 {
		return copyValues[middle]
	}
	return (copyValues[middle-1] + copyValues[middle]) / 2
}

func Percentile(values []float64, ratio float64) float64 {
	if len(values) == 0 {
		return 0
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	copyValues := append([]float64(nil), values...)
	for index := 0; index < len(copyValues); index++ {
		for next := index + 1; next < len(copyValues); next++ {
			if copyValues[next] < copyValues[index] {
				copyValues[index], copyValues[next] = copyValues[next], copyValues[index]
			}
		}
	}
	position := int(math.Round(float64(len(copyValues)-1) * ratio))
	return copyValues[position]
}

func Summary(values []float64) map[string]float64 {
	minimum, maximum := Range(values)
	return map[string]float64{"mean": Mean(values), "median": Median(values), "p25": Percentile(values, .25), "p75": Percentile(values, .75), "min": minimum, "max": maximum, "stability": Stability(values)}
}
