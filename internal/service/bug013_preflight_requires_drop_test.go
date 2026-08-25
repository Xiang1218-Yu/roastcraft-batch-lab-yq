package service

import (
	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"testing"
)

// coverage: internal/domain/roast.go
// coverage: internal/repository/roast_repo.go
// coverage: internal/service/roast_service.go
// coverage: internal/transport/http/roast_handler.go

func TestBug013PreflightRequiresDrop(t *testing.T) {
	store := repository.NewStore()
	store.Processes["batch-013"] = domain.RoastProcess{
		BatchID: "batch-013",
		Checkpoints: []domain.RoastCheckpoint{
			{Stage: domain.StageCharge, Seconds: 10, BeanTemp: 180, Weight: 100},
			{Stage: domain.StageYellow, Seconds: 40, BeanTemp: 190, Weight: 98},
			{Stage: domain.StageFirstCrack, Seconds: 70, BeanTemp: 200, Weight: 96},
		},
	}
	service := RoastService{Repo: &repository.RoastRepository{Store: store}}
	preflight := service.Preflight("batch-013")
	if preflight["complete"] == true {
		t.Fatalf("incomplete process marked complete: %#v", preflight)
	}
}

func TestBug013CompleteCurveStillPassesPreflight(t *testing.T) {
	process := domain.RoastProcess{BatchID: "batch-013", Checkpoints: []domain.RoastCheckpoint{
		{Stage: domain.StageCharge}, {Stage: domain.StageYellow},
		{Stage: domain.StageFirstCrack}, {Stage: domain.StageDrop},
	}}
	if !process.CompleteEnough() {
		t.Fatal("complete curve was rejected")
	}
}
