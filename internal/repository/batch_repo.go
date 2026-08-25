package repository

import (
	"sort"
	"strings"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/pkg/errors"
)

type BatchRepository struct {
	Store *Store
}

func (r BatchRepository) Save(batch domain.RoastBatch) domain.RoastBatch {
	unlock := r.Store.Lock()
	defer unlock()
	r.Store.Batches[batch.ID] = batch
	return batch
}

func (r BatchRepository) Get(id string) (domain.RoastBatch, error) {
	unlock := r.Store.Read()
	defer unlock()
	batch, ok := r.Store.Batches[id]
	if !ok {
		return domain.RoastBatch{}, errors.ErrNotFound
	}
	return batch, nil
}

func (r BatchRepository) List(query string) []domain.RoastBatch {
	unlock := r.Store.Read()
	defer unlock()
	result := make([]domain.RoastBatch, 0)
	query = strings.ToLower(strings.TrimSpace(query))
	for _, batch := range r.Store.Batches {
		if query == "" || strings.Contains(strings.ToLower(batch.Name), query) || strings.Contains(strings.ToLower(string(batch.Status)), query) {
			result = append(result, batch)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].UpdatedAt.After(result[j].UpdatedAt) })
	return result
}

func (r BatchRepository) Statuses() map[domain.BatchStatus]int {
	unlock := r.Store.Read()
	defer unlock()
	result := map[domain.BatchStatus]int{}
	for _, batch := range r.Store.Batches {
		result[batch.Status]++
	}
	return result
}

func (r BatchRepository) ReviewQueueCandidates() []domain.RoastBatch {
	result := make([]domain.RoastBatch, 0)
	for _, batch := range r.List("") {
		if batch.Status == domain.StatusRetest || batch.Status == domain.StatusRework {
			result = append(result, batch)
		}
	}
	return result
}

func (r BatchRepository) ByStatus(status domain.BatchStatus) []domain.RoastBatch {
	unlock := r.Store.Read()
	defer unlock()
	result := make([]domain.RoastBatch, 0)
	for _, batch := range r.Store.Batches {
		if batch.Status == status {
			result = append(result, batch)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].UpdatedAt.After(result[j].UpdatedAt) })
	return result
}

func (r BatchRepository) RestingReady(now time.Time) []domain.RoastBatch {
	result := make([]domain.RoastBatch, 0)
	for _, batch := range r.ByStatus(domain.StatusResting) {
		if batch.Rest.Ready(now) {
			result = append(result, batch)
		}
	}
	return result
}

func (r BatchRepository) SearchTokens(query string) []domain.RoastBatch {
	query = strings.TrimSpace(query)
	if query == "" {
		return r.List("")
	}
	tokens := strings.Fields(strings.ToLower(query))
	result := make([]domain.RoastBatch, 0)
	for _, batch := range r.List("") {
		text := strings.ToLower(batch.SearchText())
		matched := true
		for _, token := range tokens {
			if !strings.Contains(text, token) {
				matched = false
				break
			}
		}
		if matched {
			result = append(result, batch)
		}
	}
	return result
}

func (r BatchRepository) Timeline(id string) []map[string]any {
	batch, err := r.Get(id)
	if err != nil {
		return []map[string]any{}
	}
	return []map[string]any{
		{"label": "创建", "at": batch.CreatedAt, "status": domain.StatusPlanned},
		{"label": "当前", "at": batch.UpdatedAt, "status": batch.Status, "progress": batch.Progress(time.Now().UTC())},
	}
}
