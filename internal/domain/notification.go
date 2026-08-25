package domain

import "time"

type NotificationStatus string

const (
	NotificationOpen NotificationStatus = "open"
	NotificationDone NotificationStatus = "done"
)

type Notification struct {
	ID          string             `json:"id"`
	BatchID     string             `json:"batch_id"`
	Kind        string             `json:"kind"`
	Title       string             `json:"title"`
	Message     string             `json:"message"`
	Status      NotificationStatus `json:"status"`
	DueAt       time.Time          `json:"due_at"`
	CreatedAt   time.Time          `json:"created_at"`
	CompletedAt *time.Time         `json:"completed_at,omitempty"`
}

func (n *Notification) Complete(now time.Time) {
	n.Status = NotificationDone
	n.CompletedAt = &now
}

func (n Notification) IsDue(now time.Time) bool {
	return n.Status == NotificationOpen && !now.Before(n.DueAt)
}

func (n Notification) Urgency(now time.Time) string {
	if n.Status == NotificationDone {
		return "done"
	}
	if n.DueAt.Before(now.Add(-24 * time.Hour)) {
		return "overdue"
	}
	if n.IsDue(now) {
		return "due"
	}
	return "scheduled"
}

func (n Notification) ActionLabel() string {
	switch n.Kind {
	case "rest_window":
		return "安排杯测"
	case "quality_review":
		return "打开质量闸门"
	case "snapshot":
		return "查看快照"
	default:
		return "查看提醒"
	}
}
