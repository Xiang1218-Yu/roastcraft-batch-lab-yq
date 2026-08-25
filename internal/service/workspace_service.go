package service

import (
	"sort"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/pkg/coffee"
)

type WorkspaceService struct {
	Batches       *repository.BatchRepository
	Profiles      *repository.ProfileRepository
	Quality       *repository.QualityRepository
	Notifications *repository.NotificationRepository
	Audits        *repository.AuditRepository
}

func (s WorkspaceService) Dashboard() map[string]any {
	batches := s.Batches.List("")
	statuses := s.Batches.Statuses()
	decisions := s.Quality.List()
	scores := make([]float64, 0, len(decisions))
	for _, decision := range decisions {
		scores = append(scores, decision.Score)
	}
	latest := append([]domain.RoastBatch(nil), batches...)
	sort.Slice(latest, func(i, j int) bool { return latest[i].CreatedAt.After(latest[j].CreatedAt) })
	if len(latest) > 5 {
		latest = latest[:5]
	}
	return map[string]any{
		"generated_at":       time.Now().UTC(),
		"batch_count":        len(batches),
		"status_counts":      statuses,
		"decision_count":     len(decisions),
		"average_score":      coffee.Mean(scores),
		"open_notifications": len(s.Notifications.Open()),
		"published_profiles": len(s.Profiles.Published()),
		"recent_batches":     latest,
		"blocking_quality":   len(s.Quality.Pending()),
		"severe_defects":     s.Quality.SeverityTotal(),
		"audit_events":       s.auditCount(),
	}
}

func (s WorkspaceService) NotificationsList() []domain.Notification {
	return s.Notifications.Open()
}

func (s WorkspaceService) auditCount() int {
	if s.Audits == nil {
		return 0
	}
	return len(s.Audits.Since(time.Time{}))
}

func (s WorkspaceService) Actions() []map[string]any {
	result := make([]map[string]any, 0)
	for _, batch := range s.Batches.RestingReady(time.Now().UTC()) {
		result = append(result, map[string]any{"type": "cupping", "batch_id": batch.ID, "title": batch.Name + " 可以杯测"})
	}
	for _, decision := range s.Quality.Pending() {
		result = append(result, map[string]any{"type": "quality", "batch_id": decision.BatchID, "title": "需要处理质量结果", "priority": decision.Priority()})
	}
	return result
}

func (s WorkspaceService) QualityDigest() map[string]any {
	decisions := s.Quality.List()
	statusCounts := s.Quality.StatusCounts()
	scores := make([]float64, 0, len(decisions))
	for _, decision := range decisions {
		scores = append(scores, decision.Score)
	}
	return map[string]any{
		"decision_count": len(decisions),
		"status_counts":  statusCounts,
		"score_summary":  coffee.Summary(scores),
		"average_score":  s.Quality.AverageScore(),
		"severe_defects": s.Quality.SeverityTotal(),
		"top_reasons":    s.Quality.ExplainAll(),
	}
}

func (s WorkspaceService) BatchDigest() []map[string]any {
	result := make([]map[string]any, 0)
	now := time.Now().UTC()
	for _, batch := range s.Batches.List("") {
		result = append(result, map[string]any{
			"id":           batch.ID,
			"name":         batch.Name,
			"status":       batch.Status,
			"label":        domain.StatusLabel(batch.Status),
			"progress":     batch.Progress(now),
			"risk_flags":   batch.RiskFlags(now),
			"stale":        batch.IsStale(now, 72*time.Hour),
			"next_actions": batch.NextActions(now),
		})
	}
	return result
}

func (s WorkspaceService) NotificationDigest() []map[string]any {
	now := time.Now().UTC()
	result := make([]map[string]any, 0)
	for _, item := range s.Notifications.Open() {
		result = append(result, map[string]any{
			"id":       item.ID,
			"batch_id": item.BatchID,
			"title":    item.Title,
			"kind":     item.Kind,
			"urgency":  item.Urgency(now),
			"action":   item.ActionLabel(),
			"due_at":   item.DueAt,
		})
	}
	return result
}

func (s WorkspaceService) Health() map[string]any {
	value := map[string]any{"counts": map[string]int{}, "valid": true, "issues": []string{}}
	if s.Batches == nil || s.Batches.Store == nil {
		value["valid"] = false
		value["issues"] = []string{"batch store is unavailable"}
		return value
	}
	value["counts"] = s.Batches.Store.Counts()
	issues := s.Batches.Store.Validate()
	value["issues"] = issues
	value["valid"] = len(issues) == 0
	return value
}

func (s WorkspaceService) Diagnostic() map[string]any {
	now := time.Now().UTC()
	notificationBatches := map[string]int{}
	for _, batch := range s.Batches.List("") {
		notificationBatches[batch.ID] = len(s.Notifications.ByBatch(batch.ID))
	}
	return map[string]any{
		"health":               s.Health(),
		"batch_digest":         s.BatchDigest(),
		"quality_digest":       s.QualityDigest(),
		"notification_urgency": s.Notifications.UrgencyCounts(now),
		"due_batch_ids":        s.Notifications.DueBatchIDs(now),
		"notification_batches": notificationBatches,
		"notification_count":   len(s.Notifications.Open()),
		"action_count":         len(s.Actions()),
		"notification_digest":  s.NotificationDigest(),
	}
}
