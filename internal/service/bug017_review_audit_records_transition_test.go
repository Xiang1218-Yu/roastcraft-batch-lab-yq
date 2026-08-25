package service

import (
	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"testing"
)

// coverage: internal/domain/audit.go
// coverage: internal/service/review_service.go
// coverage: internal/service/audit_service.go
// coverage: internal/observability/audit_log.go
// coverage: internal/transport/http/audit_handler.go

func TestBug017ReviewAuditRecordsTransition(t *testing.T) {
	store := repository.NewStore()
	store.Batches["batch-017"] = domain.RoastBatch{ID: "batch-017", Status: domain.StatusReview}
	audit := AuditService{Repo: &repository.AuditRepository{Store: store}}
	review := ReviewService{Batches: &repository.BatchRepository{Store: store}, Audits: &audit}
	if _, err := review.Resolve("batch-017", domain.StatusApproved, "reviewer"); err != nil {
		t.Fatal(err)
	}
	entries := audit.ForBatch("batch-017", "")
	if len(entries) != 1 {
		t.Fatalf("audit entries = %d, want 1", len(entries))
	}
	if entries[0].Before != domain.StatusReview || entries[0].After != domain.StatusApproved {
		t.Fatalf("transition = %s -> %s", entries[0].Before, entries[0].After)
	}
}

func TestBug017AuditExplainKeepsNoopEvents(t *testing.T) {
	entry := domain.AuditEntry{Before: domain.StatusReview, After: domain.StatusReview}
	value := (AuditService{}).Explain(entry)
	if value["transition"] != "review -> review" {
		t.Fatalf("noop transition = %#v", value["transition"])
	}
}
