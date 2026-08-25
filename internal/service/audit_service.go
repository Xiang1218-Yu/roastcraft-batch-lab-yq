package service

import (
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/pkg/ids"
)

type AuditService struct {
	Repo *repository.AuditRepository
}

func (s AuditService) Record(batchID, action, actor string, before, after domain.BatchStatus, ruleVersion string, details map[string]string) domain.AuditEntry {
	if details == nil {
		details = map[string]string{}
	}
	return s.Repo.Append(domain.AuditEntry{
		ID: ids.Event(), BatchID: batchID, Action: action, Actor: actor,
		Before: before, After: after, RuleVersion: ruleVersion, Details: details, CreatedAt: time.Now().UTC(),
	})
}

func (s AuditService) ForBatch(batchID, query string) []domain.AuditEntry {
	return s.Repo.Search(batchID, query)
}

func (s AuditService) ActionSummary(batchID string) map[string]int {
	return s.Repo.ActionCounts(batchID)
}

func (s AuditService) Recent(hours int) []domain.AuditEntry {
	if hours <= 0 {
		hours = 24
	}
	return s.Repo.Since(time.Now().UTC().Add(-time.Duration(hours) * time.Hour))
}

func (s AuditService) Explain(entry domain.AuditEntry) map[string]any {
	return map[string]any{
		"id": entry.ID, "batch_id": entry.BatchID, "action": entry.Action,
		"short_id": ids.Short(entry.ID),
		"actor":    entry.Actor, "before": entry.Before, "after": entry.After,
		"rule_version": entry.RuleVersion, "details": entry.Details,
		"created_at": entry.CreatedAt, "search_text": entry.SearchText(),
	}
}

func (s AuditService) BatchDigest(batchID string) map[string]any {
	value := s.Repo.ExplainBatch(batchID)
	value["status_source"] = "latest-audit"
	return value
}

func (s AuditService) ActorDigest(batchID string) []map[string]any {
	entries := s.Repo.ForBatch(batchID)
	result := make([]map[string]any, 0)
	for actor, count := range s.Repo.ActorCounts(batchID) {
		result = append(result, map[string]any{"actor": actor, "events": count, "first": firstActorEvent(entries, actor), "last": lastActorEvent(entries, actor)})
	}
	return result
}

func firstActorEvent(entries []domain.AuditEntry, actor string) time.Time {
	for _, entry := range entries {
		if entry.Actor == actor {
			return entry.CreatedAt
		}
	}
	return time.Time{}
}

func lastActorEvent(entries []domain.AuditEntry, actor string) time.Time {
	for index := len(entries) - 1; index >= 0; index-- {
		if entries[index].Actor == actor {
			return entries[index].CreatedAt
		}
	}
	return time.Time{}
}
