package repository

import (
	"sort"
	"strings"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/pkg/errors"
)

type QualityRepository struct {
	Store *Store
}

func (r QualityRepository) Save(decision domain.QualityDecision) domain.QualityDecision {
	unlock := r.Store.Lock()
	defer unlock()
	r.Store.Decisions[decision.BatchID] = decision
	return decision
}

func (r QualityRepository) Get(batchID string) (domain.QualityDecision, error) {
	unlock := r.Store.Read()
	defer unlock()
	decision, ok := r.Store.Decisions[batchID]
	if !ok {
		return domain.QualityDecision{}, errors.ErrNotFound
	}
	return decision, nil
}

func (r QualityRepository) List() []domain.QualityDecision {
	unlock := r.Store.Read()
	defer unlock()
	result := make([]domain.QualityDecision, 0, len(r.Store.Decisions))
	for _, decision := range r.Store.Decisions {
		result = append(result, decision)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.After(result[j].CreatedAt) })
	return result
}

func (r QualityRepository) Pending() []domain.QualityDecision {
	result := r.List()
	pending := make([]domain.QualityDecision, 0)
	for _, decision := range result {
		if decision.Status == domain.QualityPending || decision.Status == domain.QualityRetest {
			pending = append(pending, decision)
		}
	}
	return pending
}

func (r QualityRepository) ByStatus(status domain.QualityStatus) []domain.QualityDecision {
	result := make([]domain.QualityDecision, 0)
	for _, decision := range r.List() {
		if decision.Status == status {
			result = append(result, decision)
		}
	}
	return result
}

func (r QualityRepository) Reasons(query string) []string {
	result := make([]string, 0)
	for _, decision := range r.List() {
		for _, reason := range decision.Reasons {
			if query == "" || strings.Contains(strings.ToLower(reason), strings.ToLower(query)) {
				result = append(result, reason)
			}
		}
	}
	return result
}

func (r QualityRepository) SeverityTotal() int {
	total := 0
	for _, decision := range r.List() {
		total += decision.SevereDefects
	}
	return total
}

func (r QualityRepository) AverageScore() float64 {
	items := r.List()
	if len(items) == 0 {
		return 0
	}
	total := 0.0
	for _, item := range items {
		total += item.Score
	}
	return total / float64(len(items))
}

func (r QualityRepository) StatusCounts() map[domain.QualityStatus]int {
	result := map[domain.QualityStatus]int{}
	for _, item := range r.List() {
		result[item.Status]++
	}
	return result
}

func (r QualityRepository) ExplainAll() []map[string]any {
	result := make([]map[string]any, 0)
	for _, item := range domain.SortDecisions(r.List()) {
		result = append(result, map[string]any{
			"batch_id": item.BatchID,
			"status":   item.Status,
			"score":    item.Score,
			"priority": item.Priority(),
			"reasons":  item.Reasons,
		})
	}
	return result
}
