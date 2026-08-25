package coffee

import "sort"

type Point struct {
	Stage   string  `json:"stage"`
	Seconds int     `json:"seconds"`
	Temp    float64 `json:"temperature"`
}

func (p Point) Valid() bool {
	return p.Stage != "" && p.Seconds >= 0 && p.Seconds <= 3600 && p.Temp >= 0 && p.Temp <= 260
}

func SortPoints(points []Point) []Point {
	result := append([]Point(nil), points...)
	sort.SliceStable(result, func(i, j int) bool {
		return result[i].Seconds < result[j].Seconds
	})
	return result
}

func Duration(points []Point) int {
	sorted := SortPoints(points)
	if len(sorted) == 0 {
		return 0
	}
	return sorted[len(sorted)-1].Seconds
}

func DevelopmentRatio(points []Point) float64 {
	sorted := SortPoints(points)
	if len(sorted) < 2 || sorted[len(sorted)-1].Seconds == 0 {
		return 0
	}
	firstCrack := sorted[len(sorted)-1].Seconds
	for _, point := range sorted {
		if point.Stage == "first_crack" {
			firstCrack = point.Seconds
			break
		}
	}
	return float64(sorted[len(sorted)-1].Seconds-firstCrack) / float64(sorted[len(sorted)-1].Seconds)
}

func Difference(left, right []Point) map[string]float64 {
	result := map[string]float64{}
	for _, point := range SortPoints(left) {
		result[point.Stage] = point.Temp
	}
	for _, point := range SortPoints(right) {
		result[point.Stage] -= point.Temp
	}
	return result
}

func StageNames(points []Point) []string {
	result := make([]string, 0, len(points))
	for _, point := range SortPoints(points) {
		result = append(result, point.Stage)
	}
	return result
}

func TemperatureAt(points []Point, stage string) float64 {
	for _, point := range points {
		if point.Stage == stage {
			return point.Temp
		}
	}
	return 0
}

func TimeAt(points []Point, stage string) int {
	for _, point := range points {
		if point.Stage == stage {
			return point.Seconds
		}
	}
	return 0
}

func StageIntervals(points []Point) map[string]int {
	sorted := SortPoints(points)
	result := map[string]int{}
	for index := 1; index < len(sorted); index++ {
		result[sorted[index].Stage] = sorted[index].Seconds - sorted[index-1].Seconds
	}
	return result
}

func CurveReport(points []Point) map[string]any {
	return map[string]any{
		"duration":                Duration(points),
		"development_ratio":       DevelopmentRatio(points),
		"stages":                  StageNames(points),
		"intervals":               StageIntervals(points),
		"first_crack_temperature": TemperatureAt(points, "first_crack"),
		"drop_temperature":        TemperatureAt(points, "drop"),
	}
}
