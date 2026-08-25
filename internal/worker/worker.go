package worker

import (
	"context"
	"sync"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/persistence"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/internal/service"
)

type Dependencies struct {
	Store         *repository.Store
	Batches       *repository.BatchRepository
	Notifications *repository.NotificationRepository
	Quality       *service.QualityService
	Snapshot      persistence.Snapshot
	Journal       *persistence.Journal
	Interval      time.Duration
}

type Worker struct {
	deps   Dependencies
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func New(deps Dependencies) *Worker {
	if deps.Interval <= 0 {
		deps.Interval = 15 * time.Second
	}
	return &Worker{deps: deps}
}

func (w *Worker) Run(ctx context.Context) {
	if w.cancel != nil {
		return
	}
	workerCtx, cancel := context.WithCancel(ctx)
	w.cancel = cancel
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		ticker := time.NewTicker(w.deps.Interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				w.Tick()
			case <-workerCtx.Done():
				return
			}
		}
	}()
}

func (w *Worker) Tick() {
	ReminderJob{Batches: w.deps.Batches, Notifications: w.deps.Notifications}.Run(time.Now().UTC())
	QualityRecheckJob{Batches: w.deps.Batches, Quality: w.deps.Quality}.Run()
	SnapshotJob{Snapshot: w.deps.Snapshot, Store: w.deps.Store}.Run()
}

func (w *Worker) Stop() {
	if w.cancel != nil {
		w.cancel()
	}
	w.wg.Wait()
}

func (w *Worker) RunOnce() map[string]any {
	before := w.deps.Snapshot.Size()
	w.Tick()
	after := w.deps.Snapshot.Size()
	if audits, ok := w.deps.Store.Snapshot()["audits"].([]domain.AuditEntry); ok {
		journalSize := w.deps.Journal.Size()
		if len(audits) > journalSize {
			w.deps.Journal.AppendMany(audits[journalSize:])
		}
	}
	preview := w.deps.Journal.Peek(10)
	processed := w.deps.Journal.Next(10)
	return map[string]any{
		"notifications":     len(w.deps.Notifications.Open()),
		"pending_quality":   len(w.deps.Quality.Pending()),
		"snapshot_before":   before,
		"snapshot_after":    after,
		"journal":           w.deps.Journal.Summary(),
		"journal_preview":   len(preview),
		"journal_processed": len(processed),
	}
}

func (w *Worker) Status() map[string]any {
	return map[string]any{
		"running":            w.cancel != nil,
		"interval_seconds":   w.deps.Interval.Seconds(),
		"snapshot":           w.deps.Snapshot.Describe(),
		"journal":            w.deps.Journal.Summary(),
		"open_notifications": len(w.deps.Notifications.Open()),
		"pending_work":       w.PendingWork(),
		"quality_estimate":   (QualityRecheckJob{Batches: w.deps.Batches, Quality: w.deps.Quality}).Estimate(),
	}
}

func (w *Worker) PendingWork() []map[string]any {
	result := make([]map[string]any, 0)
	for _, item := range w.deps.Notifications.Open() {
		result = append(result, map[string]any{"kind": "notification", "id": item.ID, "batch_id": item.BatchID, "due_at": item.DueAt})
	}
	for _, item := range w.deps.Quality.Pending() {
		result = append(result, map[string]any{"kind": "quality", "batch_id": item.BatchID, "priority": item.Priority(), "status": item.Status})
	}
	return result
}
