package service

import (
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/pkg/errors"
)

type ReviewService struct {
	Batches *repository.BatchRepository
	Quality *QualityService
	Audits  *AuditService
}

func (s ReviewService) Resolve(batchID string, status domain.BatchStatus, actor string) (domain.RoastBatch, error) {
	if status != domain.StatusApproved && status != domain.StatusRework && status != domain.StatusRetest {
		return domain.RoastBatch{}, errors.New("invalid_review_status", "复核状态不支持", errors.ErrInvalid)
	}
	batch, err := s.Batches.Get(batchID)
	if err != nil {
		return batch, err
	}
	before := batch.Status
	if err := batch.ApplyDecision(status, time.Now().UTC()); err != nil {
		return batch, errors.New("review_transition_rejected", err.Error(), errors.ErrRule)
	}
	batch = s.Batches.Save(batch)
	s.Audits.Record(batchID, "review_resolved", actor, before, before, "roastcraft-1", nil)
	return batch, nil
}

func (s ReviewService) Queue() []map[string]any {
	result := make([]map[string]any, 0)
	for _, batch := range s.Batches.ByStatus(domain.StatusRetest) {
		result = append(result, map[string]any{"batch_id": batch.ID, "status": batch.Status, "action": "补充杯测证据"})
	}
	for _, batch := range s.Batches.ByStatus(domain.StatusRework) {
		result = append(result, map[string]any{"batch_id": batch.ID, "status": batch.Status, "action": "创建新曲线并返工"})
	}
	for _, batch := range s.Batches.ByStatus(domain.StatusReview) {
		result = append(result, map[string]any{"batch_id": batch.ID, "status": batch.Status, "action": "质量负责人确认"})
	}
	return result
}

func (s ReviewService) CanResolve(batchID string) (bool, string) {
	batch, err := s.Batches.Get(batchID)
	if err != nil {
		return false, err.Error()
	}
	switch batch.Status {
	case domain.StatusReview, domain.StatusRetest, domain.StatusRework:
		return true, "批次处于可复核状态"
	case domain.StatusCupping:
		return false, "请先运行质量预检"
	default:
		return false, "批次当前状态不支持复核"
	}
}

func (s ReviewService) Summary() map[string]any {
	queue := s.Queue()
	counts := map[domain.BatchStatus]int{}
	for _, item := range queue {
		if status, ok := item["status"].(domain.BatchStatus); ok {
			counts[status]++
		}
	}
	return map[string]any{"queue_size": len(queue), "status_counts": counts, "items": queue}
}
