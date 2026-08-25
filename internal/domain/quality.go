package domain

import (
	"sort"
	"strings"
	"time"
)

type QualityStatus string

const (
	QualityPending  QualityStatus = "pending"
	QualityApproved QualityStatus = "approved"
	QualityRework   QualityStatus = "rework"
	QualityRetest   QualityStatus = "retest"
)

type QualityDecision struct {
	ID            string        `json:"id"`
	BatchID       string        `json:"batch_id"`
	Status        QualityStatus `json:"status"`
	Score         float64       `json:"score"`
	WeightLoss    float64       `json:"weight_loss"`
	DefectCount   int           `json:"defect_count"`
	SevereDefects int           `json:"severe_defects"`
	Reasons       []string      `json:"reasons"`
	RuleVersion   string        `json:"rule_version"`
	CreatedBy     string        `json:"created_by"`
	CreatedAt     time.Time     `json:"created_at"`
}

func (q QualityDecision) Blocking() bool {
	return q.Status == QualityRework || q.Status == QualityRetest
}

func (q QualityDecision) StatusLabel() string {
	return map[QualityStatus]string{QualityPending: "待处理", QualityApproved: "已合格", QualityRework: "返工", QualityRetest: "待复测"}[q.Status]
}

func (q QualityDecision) ReasonGroups() map[string][]string {
	groups := map[string][]string{"process": {}, "weight": {}, "cupping": {}, "defect": {}, "other": {}}
	for _, reason := range q.Reasons {
		lower := strings.ToLower(reason)
		switch {
		case strings.Contains(lower, "节点") || strings.Contains(lower, "过程"):
			groups["process"] = append(groups["process"], reason)
		case strings.Contains(lower, "失重"):
			groups["weight"] = append(groups["weight"], reason)
		case strings.Contains(lower, "杯测") || strings.Contains(lower, "评分"):
			groups["cupping"] = append(groups["cupping"], reason)
		case strings.Contains(lower, "缺陷"):
			groups["defect"] = append(groups["defect"], reason)
		default:
			groups["other"] = append(groups["other"], reason)
		}
	}
	return groups
}

func (q QualityDecision) Priority() int {
	if q.SevereDefects > 0 {
		return 3
	}
	if q.Blocking() {
		return 2
	}
	if q.Status == QualityPending {
		return 1
	}
	return 0
}

func SortDecisions(decisions []QualityDecision) []QualityDecision {
	result := append([]QualityDecision(nil), decisions...)
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Priority() == result[j].Priority() {
			return result[i].CreatedAt.After(result[j].CreatedAt)
		}
		return result[i].Priority() > result[j].Priority()
	})
	return result
}

func (q QualityDecision) ActionLabel() string {
	switch q.Status {
	case QualityApproved:
		return "可以封存批次"
	case QualityRework:
		return "创建返工方案"
	case QualityRetest:
		return "补充证据并复测"
	default:
		return "继续收集质量证据"
	}
}

func (q QualityDecision) ScoreLabel() string {
	switch {
	case q.Score >= 52:
		return "优秀"
	case q.Score >= 45:
		return "良好"
	case q.Score >= 38:
		return "可讨论"
	default:
		return "需要改进"
	}
}

func (q QualityDecision) Digest() map[string]any {
	return map[string]any{
		"batch_id":    q.BatchID,
		"status":      q.StatusLabel(),
		"score":       q.Score,
		"score_label": q.ScoreLabel(),
		"action":      q.ActionLabel(),
		"blocking":    q.Blocking(),
		"reasons":     q.Reasons,
	}
}
