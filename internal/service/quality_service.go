package service

import (
	"fmt"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/internal/rules"
	"roastcraft-batch-lab-yq/pkg/errors"
	"roastcraft-batch-lab-yq/pkg/ids"
)

type QualityService struct {
	Batches  *repository.BatchRepository
	Roasts   *repository.RoastRepository
	Cuppings *repository.CuppingRepository
	Repo     *repository.QualityRepository
	Audits   *AuditService
	Weight   rules.WeightLossRule
	Cupping  rules.CuppingGate
	Defects  rules.DefectGate
	Now      func() time.Time
}

func (s QualityService) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now().UTC()
}

func (s QualityService) Evaluate(batchID, actor string) (domain.QualityDecision, error) {
	batch, err := s.Batches.Get(batchID)
	if err != nil {
		return domain.QualityDecision{}, err
	}
	process, err := s.Roasts.GetProcess(batchID)
	if err != nil {
		return domain.QualityDecision{}, err
	}
	session, err := s.Cuppings.ForBatch(batchID)
	if err != nil {
		return domain.QualityDecision{}, errors.New("cupping_missing", "缺少杯测场次", errors.ErrRule)
	}
	reasons := make([]string, 0)
	if !process.CompleteEnough() {
		reasons = append(reasons, "烘焙过程缺少关键节点")
	}
	loss, lossStatus, _ := s.Weight.Evaluate(batch)
	if lossStatus != "within_range" {
		reasons = append(reasons, "失重率不在目标区间")
	}
	cuppingOK, cuppingReasons := s.Cupping.Evaluate(session)
	reasons = append(reasons, cuppingReasons...)
	defectOK, defectReasons := s.Defects.Evaluate(session)
	reasons = append(reasons, defectReasons...)
	average := s.Cupping.Average(session)
	_, severe := s.Defects.Count(session)
	status := domain.QualityApproved
	if len(reasons) > 0 || !cuppingOK || !defectOK {
		status = domain.QualityRetest
		if severe >= s.Defects.SevereLimit {
			status = domain.QualityRework
		}
	}
	decision := domain.QualityDecision{
		ID: ids.New("decision"), BatchID: batchID, Status: status,
		Score: average.Total(), WeightLoss: loss, DefectCount: len(reasons),
		SevereDefects: severe, Reasons: reasons, RuleVersion: "roastcraft-1",
		CreatedBy: actor, CreatedAt: s.now(),
	}
	decision = s.Repo.Save(decision)
	targetStatus := domain.StatusApproved
	if status == domain.QualityRework {
		targetStatus = domain.StatusRework
	} else if status == domain.QualityRetest {
		targetStatus = domain.StatusRetest
	}
	if err := batch.ApplyDecision(targetStatus, s.now()); err == nil {
		s.Batches.Save(batch)
		s.Audits.Record(batchID, "quality_evaluated", actor, domain.StatusCupping, batch.Status, "roastcraft-1", map[string]string{"score": fmt.Sprintf("%.2f", decision.Score), "status": string(status)})
	}
	return decision, nil
}

func (s QualityService) Get(batchID string) (domain.QualityDecision, error) {
	return s.Repo.Get(batchID)
}

func (s QualityService) Pending() []domain.QualityDecision {
	return domain.SortDecisions(s.Repo.Pending())
}

func (s QualityService) Explanation(batchID string) (map[string]any, error) {
	decision, err := s.Repo.Get(batchID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"batch_id":        batchID,
		"status":          decision.Status,
		"status_label":    decision.StatusLabel(),
		"blocking":        decision.Blocking(),
		"priority":        decision.Priority(),
		"score":           decision.Score,
		"weight_loss":     decision.WeightLoss,
		"defect_count":    decision.DefectCount,
		"severe_defects":  decision.SevereDefects,
		"reason_groups":   decision.ReasonGroups(),
		"rule_version":    decision.RuleVersion,
		"created_by":      decision.CreatedBy,
		"decision_digest": decision.Digest(),
		"action":          decision.ActionLabel(),
		"score_label":     decision.ScoreLabel(),
		"severe_defect":   decision.SevereDefects > 0,
	}, nil
}

func (s QualityService) ReasonCatalog() map[string]int {
	result := map[string]int{}
	for _, reason := range s.Repo.Reasons("") {
		result[reason]++
	}
	return result
}

func (s QualityService) Recheck(batchID, actor string) (domain.QualityDecision, error) {
	if _, err := s.Batches.Get(batchID); err != nil {
		return domain.QualityDecision{}, err
	}
	return s.Evaluate(batchID, actor)
}

func (s QualityService) Publishability(batchID string) (map[string]any, error) {
	batch, err := s.Batches.Get(batchID)
	if err != nil {
		return nil, err
	}
	decision, err := s.Repo.Get(batchID)
	if err != nil {
		return nil, err
	}
	session, err := s.Cuppings.ForBatch(batchID)
	if err != nil {
		return nil, err
	}
	process, err := s.Roasts.GetProcess(batchID)
	if err != nil {
		return nil, err
	}
	checks := map[string]bool{
		"batch_approved":     batch.Status == domain.StatusApproved,
		"quality_approved":   decision.Status == domain.QualityApproved,
		"cupping_complete":   session.ReadyForDecision(),
		"process_complete":   process.CompleteEnough(),
		"no_severe_defect":   decision.SevereDefects == 0,
		"rule_reasons_clear": len(decision.Reasons) == 0,
	}
	ok := true
	for _, passed := range checks {
		ok = ok && passed
	}
	return map[string]any{
		"batch_id":    batchID,
		"publishable": ok,
		"checks":      checks,
		"action":      decision.ActionLabel(),
		"score_label": decision.ScoreLabel(),
		"reasons":     decision.Reasons,
	}, nil
}

func (s QualityService) DecisionDigest(batchID string) (map[string]any, error) {
	decision, err := s.Repo.Get(batchID)
	if err != nil {
		return nil, err
	}
	return decision.Digest(), nil
}

func (s QualityService) DecisionAction(batchID string) (string, error) {
	decision, err := s.Repo.Get(batchID)
	if err != nil {
		return "", err
	}
	return decision.ActionLabel(), nil
}

func (s QualityService) DecisionStatusLabel(batchID string) (string, error) {
	decision, err := s.Repo.Get(batchID)
	if err != nil {
		return "", err
	}
	return decision.StatusLabel(), nil
}

func (s QualityService) DecisionScoreLabel(batchID string) (string, error) {
	decision, err := s.Repo.Get(batchID)
	if err != nil {
		return "", err
	}
	return decision.ScoreLabel(), nil
}

func (s QualityService) HasSevereDefect(batchID string) (bool, error) {
	decision, err := s.Repo.Get(batchID)
	if err != nil {
		return false, err
	}
	return decision.SevereDefects > 0, nil
}
