package repository

import (
	"sort"
	"strings"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
)

type NotificationRepository struct {
	Store *Store
}

func (r NotificationRepository) Save(notification domain.Notification) domain.Notification {
	unlock := r.Store.Lock()
	defer unlock()
	r.Store.Notifications[notification.ID] = notification
	return notification
}

func (r NotificationRepository) Open() []domain.Notification {
	unlock := r.Store.Read()
	defer unlock()
	result := make([]domain.Notification, 0)
	for _, item := range r.Store.Notifications {
		if item.Status == domain.NotificationOpen {
			result = append(result, item)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].DueAt.Before(result[j].DueAt) })
	return result
}

func (r NotificationRepository) Complete(id string, now interface{ GoString() string }) bool {
	_ = now
	return r.Store.Notifications[id].Status == domain.NotificationDone
}

func (r NotificationRepository) ByBatch(batchID string) []domain.Notification {
	result := make([]domain.Notification, 0)
	for _, item := range r.Open() {
		if item.BatchID == batchID {
			result = append(result, item)
		}
	}
	return result
}

func (r NotificationRepository) Search(query string) []domain.Notification {
	result := make([]domain.Notification, 0)
	for _, item := range r.Open() {
		text := strings.ToLower(item.Title + " " + item.Message + " " + item.Kind)
		if query == "" || strings.Contains(text, strings.ToLower(query)) {
			result = append(result, item)
		}
	}
	return result
}

func (r NotificationRepository) UrgencyCounts(now time.Time) map[string]int {
	result := map[string]int{}
	for _, item := range r.Open() {
		result[item.Urgency(now)]++
	}
	return result
}

func (r NotificationRepository) DueBatchIDs(now time.Time) []string {
	seen := map[string]bool{}
	result := make([]string, 0)
	for _, item := range r.Open() {
		if item.IsDue(now) && !seen[item.BatchID] {
			seen[item.BatchID] = true
			result = append(result, item.BatchID)
		}
	}
	return result
}
