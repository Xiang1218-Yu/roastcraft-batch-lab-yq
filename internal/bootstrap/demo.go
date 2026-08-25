package bootstrap

import (
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/pkg/ids"
)

func Seed(store *repository.Store) domain.RoastBatch {
	now := time.Now().UTC()
	batch := domain.RoastBatch{
		ID: ids.Batch(), Name: "埃塞俄比亚 日晒试烘", RoastLevel: "light",
		Bean:          domain.GreenBeanLot{ID: ids.New("bean"), Name: "埃塞俄比亚 日晒", Origin: "Ethiopia", Process: "natural", HarvestYear: now.Year(), Moisture: 10.4, CreatedAt: now},
		PlannedWeight: 500, InputWeight: 500, Status: domain.StatusPlanned, CreatedBy: "demo", CreatedAt: now, UpdatedAt: now, Version: 1,
		Rest: domain.RestWindow{StartedAt: now, EndsAt: now.Add(48 * time.Hour)},
	}
	unlock := store.Lock()
	store.Batches[batch.ID] = batch
	unlock()
	return batch
}

func SeedNotification(store *repository.Store, batch domain.RoastBatch) {
	now := time.Now().UTC()
	notice := domain.Notification{ID: ids.Notification(), BatchID: batch.ID, Kind: "rest_window", Title: "示例批次等待休息期", Message: "休息期结束后可以创建杯测场次", Status: domain.NotificationOpen, DueAt: batch.Rest.EndsAt, CreatedAt: now}
	unlock := store.Lock()
	store.Notifications[notice.ID] = notice
	unlock()
}
