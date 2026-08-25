package repository

import (
	"sort"
	"strings"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
)

type AuditRepository struct {
	Store *Store
}

func (r AuditRepository) Append(entry domain.AuditEntry) domain.AuditEntry {
	unlock := r.Store.Lock()
	defer unlock()
	r.Store.Audits = append(r.Store.Audits, entry)
	return entry
}

func (r AuditRepository) ForBatch(batchID string) []domain.AuditEntry {
	unlock := r.Store.Read()
	defer unlock()
	result := make([]domain.AuditEntry, 0)
	for _, entry := range r.Store.Audits {
		if entry.BatchID == batchID {
			result = append(result, entry)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.Before(result[j].CreatedAt) })
	return result
}

func (r AuditRepository) Search(batchID, query string) []domain.AuditEntry {
	result := r.ForBatch(batchID)
	if strings.TrimSpace(query) == "" {
		return result
	}
	filtered := make([]domain.AuditEntry, 0)
	for _, entry := range result {
		if strings.Contains(strings.ToLower(entry.SearchText()), strings.ToLower(query)) {
			filtered = append(filtered, entry)
		}
	}
	return filtered
}

func (r AuditRepository) Since(after time.Time) []domain.AuditEntry {
	unlock := r.Store.Read()
	defer unlock()
	result := make([]domain.AuditEntry, 0)
	for _, entry := range r.Store.Audits {
		if entry.CreatedAt.After(after) {
			result = append(result, entry)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.Before(result[j].CreatedAt) })
	return result
}

func (r AuditRepository) ActionCounts(batchID string) map[string]int {
	result := map[string]int{}
	for _, entry := range r.ForBatch(batchID) {
		result[entry.Action]++
	}
	return result
}

func (r AuditRepository) ActorCounts(batchID string) map[string]int {
	result := map[string]int{}
	for _, entry := range r.ForBatch(batchID) {
		result[entry.Actor]++
	}
	return result
}

func (r AuditRepository) RuleVersions(batchID string) []string {
	seen := map[string]bool{}
	result := make([]string, 0)
	for _, entry := range r.ForBatch(batchID) {
		if entry.RuleVersion != "" && !seen[entry.RuleVersion] {
			seen[entry.RuleVersion] = true
			result = append(result, entry.RuleVersion)
		}
	}
	return result
}

func (r AuditRepository) ExplainBatch(batchID string) map[string]any {
	entries := r.ForBatch(batchID)
	current := domain.BatchStatus("")
	if len(entries) > 0 {
		current = entries[len(entries)-1].SummaryStatus()
	}
	return map[string]any{
		"batch_id":       batchID,
		"current_status": current,
		"events":         len(entries),
		"actions":        r.ActionCounts(batchID),
		"actors":         r.ActorCounts(batchID),
		"rule_versions":  r.RuleVersions(batchID),
		"first_event":    firstTime(entries),
		"last_event":     lastTime(entries),
	}
}

func firstTime(entries []domain.AuditEntry) time.Time {
	if len(entries) == 0 {
		return time.Time{}
	}
	return entries[0].CreatedAt
}

func lastTime(entries []domain.AuditEntry) time.Time {
	if len(entries) == 0 {
		return time.Time{}
	}
	return entries[len(entries)-1].CreatedAt
}
