package worker

import (
	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/internal/service"
)

type QualityRecheckJob struct {
	Batches *repository.BatchRepository
	Quality *service.QualityService
}

func (j QualityRecheckJob) Run() int {
	count := 0
	for _, decision := range j.Quality.Pending() {
		if decision.Status != domain.QualityRetest {
			continue
		}
		if _, err := j.Quality.Evaluate(decision.BatchID, "quality-worker"); err == nil {
			count++
		}
	}
	return count
}

func (j QualityRecheckJob) Queue() []map[string]any {
	result := make([]map[string]any, 0)
	for _, item := range j.Quality.Pending() {
		result = append(result, map[string]any{"batch_id": item.BatchID, "status": item.Status, "priority": item.Priority(), "reasons": item.Reasons})
	}
	return result
}

func (j QualityRecheckJob) Estimate() map[string]any {
	queue := j.Queue()
	highest := 0
	for _, item := range queue {
		if value, ok := item["priority"].(int); ok && value > highest {
			highest = value
		}
	}
	return map[string]any{"queue_size": len(queue), "highest_priority": highest, "will_recheck": len(queue) > 0}
}
