package coffee

import "strings"

var AromaFamilies = map[string]string{
	"柑橘": "果酸",
	"莓果": "果酸",
	"焦糖": "甜感",
	"坚果": "甜感",
	"可可": "甜感",
	"木质": "缺陷",
	"烟熏": "缺陷",
	"发酵": "缺陷",
}

func NormalizeAroma(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "未分类"
	}
	return value
}

func Family(value string) string {
	value = NormalizeAroma(value)
	if family, ok := AromaFamilies[value]; ok {
		return family
	}
	return "其他"
}

func Classify(values []string) map[string]int {
	result := map[string]int{}
	for _, value := range values {
		result[Family(value)]++
	}
	return result
}

func DefectWords(values []string) []string {
	result := make([]string, 0)
	for _, value := range values {
		if Family(value) == "缺陷" {
			result = append(result, NormalizeAroma(value))
		}
	}
	return result
}

func FamilyNames() []string {
	return []string{"果酸", "甜感", "缺陷", "其他"}
}

func WeightedProfile(values []string) map[string]float64 {
	counts := Classify(values)
	result := map[string]float64{}
	total := 0
	for _, count := range counts {
		total += count
	}
	if total == 0 {
		return result
	}
	for _, family := range FamilyNames() {
		result[family] = float64(counts[family]) / float64(total)
	}
	return result
}

func ContainsDefect(values []string) bool {
	return len(DefectWords(values)) > 0
}

func Merge(values ...[]string) []string {
	result := make([]string, 0)
	seen := map[string]bool{}
	for _, group := range values {
		for _, value := range group {
			value = NormalizeAroma(value)
			if !seen[value] {
				seen[value] = true
				result = append(result, value)
			}
		}
	}
	return result
}
