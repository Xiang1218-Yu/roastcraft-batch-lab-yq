package http

import (
	"net/http"
	"net/http/httptest"
	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/internal/service"
	"strings"
	"testing"
	"time"
)

// coverage: internal/domain/batch.go
// coverage: internal/repository/batch_repo.go
// coverage: internal/service/review_service.go
// coverage: internal/transport/http/quality_handler.go

func TestBug011ReviewQueueKeepsAllStates(t *testing.T) {
	store := repository.NewStore()
	now := time.Now().UTC()
	store.Batches["review"] = domain.RoastBatch{ID: "review", Name: "review", Status: domain.StatusReview, UpdatedAt: now}
	store.Batches["rework"] = domain.RoastBatch{ID: "rework", Name: "rework", Status: domain.StatusRework, UpdatedAt: now}
	handlers := &Handlers{Review: service.ReviewService{Batches: &repository.BatchRepository{Store: store}}}
	request := httptest.NewRequest(http.MethodGet, "/v1/batches/review/quality?view=review-queue", nil)
	response := httptest.NewRecorder()
	handlers.QualityHTTP(response, request, "review")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "review") {
		t.Fatalf("review queue omitted review batch: code=%d body=%s", response.Code, response.Body.String())
	}
}

func TestBug011NonReviewBatchStaysOutOfQueue(t *testing.T) {
	store := repository.NewStore()
	store.Batches["planned"] = domain.RoastBatch{ID: "planned", Name: "planned", Status: domain.StatusPlanned}
	queue := (service.ReviewService{Batches: &repository.BatchRepository{Store: store}}).Queue()
	if len(queue) != 0 {
		t.Fatalf("planned batch entered queue: %#v", queue)
	}
}
