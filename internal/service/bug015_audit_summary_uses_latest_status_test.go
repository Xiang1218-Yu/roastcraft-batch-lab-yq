package service

import (
	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"testing"
	"time"
)

// coverage: internal/domain/audit.go
// coverage: internal/repository/audit_repo.go
// coverage: internal/service/audit_service.go
// coverage: internal/transport/http/audit_handler.go

func TestBug015AuditSummaryUsesLatestStatus(t *testing.T) {
	store := repository.NewStore()
	repo := &repository.AuditRepository{Store: store}
	now := time.Now().UTC()
	repo.Append(domain.AuditEntry{ID: "a1", BatchID: "batch-015", Before: domain.StatusCupping, After: domain.StatusReview, CreatedAt: now})
	repo.Append(domain.AuditEntry{ID: "a2", BatchID: "batch-015", Before: domain.StatusReview, After: domain.StatusApproved, CreatedAt: now.Add(time.Second)})
	digest := (AuditService{Repo: repo}).BatchDigest("batch-015")
	if got := digest["current_status"]; got != domain.StatusApproved {
		t.Fatalf("current status = %v, want %q", got, domain.StatusApproved)
	}
}

func TestBug015AuditDetailKeepsTransition(t *testing.T) {
	entry := domain.AuditEntry{Before: domain.StatusReview, After: domain.StatusApproved}
	value := (AuditService{}).Explain(entry)
	if value["before"] != domain.StatusReview || value["after"] != domain.StatusApproved {
		t.Fatalf("detail transition changed: %#v", value)
	}
}
