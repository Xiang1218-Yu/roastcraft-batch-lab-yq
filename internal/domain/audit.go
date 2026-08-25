package domain

import "time"

type AuditEntry struct {
	ID          string            `json:"id"`
	BatchID     string            `json:"batch_id"`
	Action      string            `json:"action"`
	Actor       string            `json:"actor"`
	Before      BatchStatus       `json:"before"`
	After       BatchStatus       `json:"after"`
	RuleVersion string            `json:"rule_version"`
	Details     map[string]string `json:"details"`
	CreatedAt   time.Time         `json:"created_at"`
}

func (a AuditEntry) TransitionLabel() string {
	return string(a.Before) + " -> " + string(a.After)
}

func (a AuditEntry) SearchText() string {
	return a.Action + " " + a.Actor + " " + string(a.Before) + " " + string(a.After)
}
