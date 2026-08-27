package bootstrap

import (
	"log"
	"os"
	"time"

	"roastcraft-batch-lab-yq/internal/config"
	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/observability"
	"roastcraft-batch-lab-yq/internal/persistence"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/internal/rules"
	"roastcraft-batch-lab-yq/internal/service"
	"roastcraft-batch-lab-yq/internal/transport/http"
	"roastcraft-batch-lab-yq/internal/worker"
)

type App struct {
	Store    *repository.Store
	Handlers *http.Handlers
	Worker   *worker.Worker
	Snapshot persistence.Snapshot
	Metrics  *observability.Metrics
}

func Build(cfg config.Config) App {
	store := repository.NewStore()
	audit := service.AuditService{Repo: &repository.AuditRepository{Store: store}}
	batch := service.BatchService{Repo: &repository.BatchRepository{Store: store}, Profiles: &repository.ProfileRepository{Store: store}, Audits: &audit, RestWindow: rules.RestWindowRule{MinimumDays: 1}}
	roast := service.RoastService{Batches: &repository.BatchRepository{Store: store}, Repo: &repository.RoastRepository{Store: store}, Audits: &audit}
	profile := service.ProfileService{Repo: &repository.ProfileRepository{Store: store}, Audits: &audit, Gate: rules.ProfileGate{}, Compare: rules.ComparisonRule{}}
	cupping := service.CuppingService{Batches: &repository.BatchRepository{Store: store}, Repo: &repository.CuppingRepository{Store: store}, Audits: &audit, Rest: rules.RestWindowRule{MinimumDays: 1}, Gate: rules.CuppingGate{MinimumTasters: 2, MaximumSpread: 8}}
	quality := service.QualityService{Batches: &repository.BatchRepository{Store: store}, Roasts: &repository.RoastRepository{Store: store}, Cuppings: &repository.CuppingRepository{Store: store}, Repo: &repository.QualityRepository{Store: store}, Audits: &audit, Weight: rules.DefaultWeightLossRule(), Cupping: rules.CuppingGate{MinimumTasters: 2, MaximumSpread: 8}, Defects: rules.DefectGate{SevereLimit: 1}}
	review := service.ReviewService{Batches: &repository.BatchRepository{Store: store}, Quality: &quality, Audits: &audit}
	workspace := service.WorkspaceService{Batches: &repository.BatchRepository{Store: store}, Profiles: &repository.ProfileRepository{Store: store}, Quality: &repository.QualityRepository{Store: store}, Notifications: &repository.NotificationRepository{Store: store}, Audits: &repository.AuditRepository{Store: store}}
	metrics := observability.NewMetrics()
	exporter := persistence.Exporter{Store: store}
	handlers := http.NewHandlers(batch, roast, profile, cupping, quality, review, audit, workspace, exporter, metrics)
	journal := persistence.NewJournal()
	snapshot := persistence.Snapshot{Path: cfg.SnapshotPath}
	workerValue := worker.New(worker.Dependencies{Store: store, Batches: &repository.BatchRepository{Store: store}, Notifications: &repository.NotificationRepository{Store: store}, Quality: &quality, Snapshot: snapshot, Journal: journal, Interval: cfg.WorkerInterval})
	if cfg.DemoData {
		batch := Seed(store)
		SeedNotification(store, batch)
	}
	auditLog := observability.AuditLog{Logger: log.New(os.Stdout, "roastcraft-audit ", log.LstdFlags)}
	startup := auditLog.Startup()
	auditLog.Write(startup)
	auditLog.WriteBatch([]domain.AuditEntry{startup})
	_ = auditLog.ActionName(startup)
	log.New(os.Stdout, "roastcraft ", log.LstdFlags).Println("application wired", time.Now().UTC().Format(time.RFC3339))
	return App{Store: store, Handlers: handlers, Worker: workerValue, Snapshot: snapshot, Metrics: metrics}
}
