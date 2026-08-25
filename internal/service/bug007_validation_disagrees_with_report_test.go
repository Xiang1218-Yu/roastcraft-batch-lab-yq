package service

import (
	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"testing"
	"time"
)

// coverage: internal/domain/roast.go
// coverage: internal/repository/roast_repo.go
// coverage: internal/service/roast_service.go
// coverage: internal/transport/http/roast_handler.go

func TestBug007ValidationDisagreesWithReport(t *testing.T) {
	store := repository.NewStore()
	store.Processes["batch-007"] = domain.RoastProcess{
		BatchID: "batch-007",
		Checkpoints: []domain.RoastCheckpoint{
			{Stage: domain.StageCharge, Seconds: 10, BeanTemp: 180, Weight: 100, CreatedAt: time.Unix(10, 0)},
			{Stage: domain.StageYellow, Seconds: 40, BeanTemp: 190, Weight: 98, CreatedAt: time.Unix(40, 0)},
			{Stage: domain.StageFirstCrack, Seconds: 70, BeanTemp: 200, Weight: 96, CreatedAt: time.Unix(70, 0)},
			{Stage: domain.StageDrop, Seconds: 100, BeanTemp: 205, Weight: 94, CreatedAt: time.Unix(100, 0)},
		},
	}
	service := RoastService{Repo: &repository.RoastRepository{Store: store}}
	ok, reasons := service.ValidateSequence("batch-007")
	if !ok || len(reasons) != 0 {
		t.Fatalf("valid curve rejected: ok=%v reasons=%v", ok, reasons)
	}
}

func TestBug007ReportStillUsesCanonicalOrder(t *testing.T) {
	process := domain.RoastProcess{
		BatchID: "batch-007",
		Checkpoints: []domain.RoastCheckpoint{
			{Stage: domain.StageDrop, Seconds: 100, BeanTemp: 205, Weight: 94},
			{Stage: domain.StageCharge, Seconds: 10, BeanTemp: 180, Weight: 100},
		},
	}
	ordered := process.SequenceStages()
	if ordered[0] != domain.StageCharge || ordered[1] != domain.StageDrop {
		t.Fatalf("canonical order = %v", ordered)
	}
}
