package observability

import (
	"encoding/json"
	"log"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
)

type AuditLog struct {
	Logger *log.Logger
}

func (a AuditLog) Write(entry domain.AuditEntry) {
	if a.Logger == nil {
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"event": "audit", "id": entry.ID, "batch_id": entry.BatchID,
		"action": entry.Action, "actor": entry.Actor, "at": entry.CreatedAt,
	})
	a.Logger.Printf("%s", payload)
}

func (a AuditLog) Startup() domain.AuditEntry {
	return domain.AuditEntry{ID: "startup", Action: "service_started", Actor: "system", CreatedAt: time.Now().UTC(), Details: map[string]string{"component": "roastcraft"}}
}

func (a AuditLog) Describe(entry domain.AuditEntry) map[string]any {
	return map[string]any{
		"id":           entry.ID,
		"batch_id":     entry.BatchID,
		"action":       entry.Action,
		"actor":        entry.Actor,
		"before":       entry.Before,
		"after":        entry.After,
		"transition":   entry.TransitionLabel(),
		"rule_version": entry.RuleVersion,
		"details":      entry.Details,
		"created_at":   entry.CreatedAt,
	}
}

func (a AuditLog) WriteBatch(entries []domain.AuditEntry) int {
	for _, entry := range entries {
		a.Write(entry)
	}
	return len(entries)
}

func (a AuditLog) ActionName(entry domain.AuditEntry) string {
	if entry.Action == "" {
		return "unknown"
	}
	return entry.Action
}
