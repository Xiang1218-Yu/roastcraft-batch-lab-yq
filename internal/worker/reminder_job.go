package worker

import (
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/pkg/ids"
)

type ReminderJob struct {
	Batches       *repository.BatchRepository
	Notifications *repository.NotificationRepository
}

func (j ReminderJob) Run(now time.Time) int {
	count := 0
	for _, batch := range j.Batches.List("") {
		if batch.Status == domain.StatusResting && !now.Before(batch.Rest.EndsAt) {
			existing := false
			for _, notification := range j.Notifications.Open() {
				if notification.BatchID == batch.ID && notification.Kind == "rest_window" {
					existing = true
				}
			}
			if !existing {
				j.Notifications.Save(domain.Notification{ID: ids.Notification(), BatchID: batch.ID, Kind: "rest_window", Title: "批次可以杯测", Message: "休息期已结束，请安排正式杯测", Status: domain.NotificationOpen, DueAt: now, CreatedAt: now})
				count++
			}
		}
	}
	return count
}

func (j ReminderJob) Due(now time.Time) []domain.Notification {
	result := make([]domain.Notification, 0)
	for _, item := range j.Notifications.Open() {
		if item.IsDue(now) {
			result = append(result, item)
		}
	}
	return result
}

func (j ReminderJob) Summary(now time.Time) map[string]any {
	due := j.Due(now)
	overdue := 0
	for _, item := range due {
		if item.Urgency(now) == "overdue" {
			overdue++
		}
	}
	return map[string]any{"open": len(j.Notifications.Open()), "due": len(due), "overdue": overdue, "ready_batches": len(j.Batches.RestingReady(now))}
}
