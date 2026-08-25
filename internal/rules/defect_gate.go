package rules

import (
	"fmt"

	"roastcraft-batch-lab-yq/internal/domain"
)

type DefectGate struct {
	SevereLimit int
}

func (g DefectGate) Count(session domain.CuppingSession) (int, int) {
	total, severe := 0, 0
	for _, submission := range session.Submissions {
		total += len(submission.Defects)
		for _, defect := range submission.Defects {
			if defect.IsSevere() {
				severe++
			}
		}
	}
	return total, severe
}

func (g DefectGate) Evaluate(session domain.CuppingSession) (bool, []string) {
	total, severe := g.Count(session)
	if severe >= g.SevereLimit {
		return false, []string{fmt.Sprintf("发现 %d 个严重缺陷，不能直接批准", severe)}
	}
	if total >= 5 {
		return false, []string{"缺陷数量较多，需要质量负责人复核"}
	}
	return true, []string{}
}

func (g DefectGate) BySeverity(session domain.CuppingSession) map[domain.DefectSeverity][]domain.DefectTag {
	result := map[domain.DefectSeverity][]domain.DefectTag{
		domain.SeverityLow: {}, domain.SeverityMedium: {}, domain.SeveritySevere: {},
	}
	for _, defect := range session.Defects() {
		result[defect.Severity] = append(result[defect.Severity], defect)
	}
	return result
}

func (g DefectGate) RecommendedAction(session domain.CuppingSession) string {
	total, severe := g.Count(session)
	if severe >= g.SevereLimit {
		return "暂停发布并创建返工方案"
	}
	if total >= 3 {
		return "安排第二轮杯测并复核缺陷来源"
	}
	if total > 0 {
		return "保留观察记录并关注下一批稳定性"
	}
	return "没有检测到缺陷标签"
}

func (g DefectGate) Report(session domain.CuppingSession) map[string]any {
	total, severe := g.Count(session)
	ok, reasons := g.Evaluate(session)
	return map[string]any{
		"ok": ok, "total": total, "severe": severe,
		"reasons": reasons, "action": g.RecommendedAction(session),
		"by_severity": g.BySeverity(session),
	}
}
