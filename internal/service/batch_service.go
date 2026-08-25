package service

import (
	"fmt"
	"strings"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/internal/rules"
	"roastcraft-batch-lab-yq/pkg/clock"
	"roastcraft-batch-lab-yq/pkg/errors"
	"roastcraft-batch-lab-yq/pkg/ids"
)

type BatchService struct {
	Repo       *repository.BatchRepository
	Profiles   *repository.ProfileRepository
	Audits     *AuditService
	RestWindow rules.RestWindowRule
	Now        func() time.Time
}

func (s BatchService) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now().UTC()
}

func (s BatchService) Create(name, origin, process, roastLevel, actor string, input domain.Weight, restDays int, profileID string) (domain.RoastBatch, error) {
	if strings.TrimSpace(name) == "" || strings.TrimSpace(origin) == "" {
		return domain.RoastBatch{}, errors.New("invalid_batch", "批次名称和产地不能为空", errors.ErrInvalid)
	}
	if !input.Valid() {
		return domain.RoastBatch{}, errors.New("invalid_weight", "投豆重量不合法", errors.ErrInvalid)
	}
	if err := s.RestWindow.Validate(restDays); err != nil {
		return domain.RoastBatch{}, errors.New("invalid_rest_window", err.Error(), errors.ErrRule)
	}
	if profileID != "" {
		if _, err := s.Profiles.Get(profileID); err != nil {
			return domain.RoastBatch{}, errors.New("profile_missing", "指定曲线不存在", err)
		}
	}
	now := s.now()
	batch := domain.RoastBatch{
		ID: ids.Batch(),
		Bean: domain.GreenBeanLot{
			ID: ids.New("bean"), Name: name + " 生豆", Origin: origin, Process: process,
			HarvestYear: now.Year(), Moisture: 10.5, CreatedAt: now,
		},
		Name: name, RoastLevel: roastLevel, PlannedWeight: input, InputWeight: input,
		Status: domain.StatusPlanned, ProfileID: profileID, CreatedBy: actor,
		CreatedAt: now, UpdatedAt: now, Version: 1,
		Rest: domain.RestWindow{StartedAt: now, EndsAt: now.Add(time.Duration(restDays) * 24 * time.Hour)},
	}
	batch = s.Repo.Save(batch)
	s.Audits.Record(batch.ID, "batch_created", actor, "", batch.Status, "roastcraft-1", map[string]string{"rest_days": fmt.Sprint(restDays)})
	return batch, nil
}

func (s BatchService) List(query string) []domain.RoastBatch {
	return s.Repo.SearchTokens(query)
}

func (s BatchService) Get(id string) (domain.RoastBatch, error) {
	return s.Repo.Get(id)
}

func (s BatchService) Start(id, actor string) (domain.RoastBatch, error) {
	batch, err := s.Repo.Get(id)
	if err != nil {
		return batch, err
	}
	before := batch.Status
	if err := batch.StartRoast(s.now()); err != nil {
		return batch, errors.New("invalid_transition", err.Error(), errors.ErrRule)
	}
	batch = s.Repo.Save(batch)
	s.Audits.Record(id, "roast_started", actor, before, batch.Status, "roastcraft-1", nil)
	return batch, nil
}

func (s BatchService) Finish(id string, output domain.Weight, actor string, restDays int) (domain.RoastBatch, error) {
	batch, err := s.Repo.Get(id)
	if err != nil {
		return batch, err
	}
	before := batch.Status
	if err := batch.FinishRoast(s.now(), output, restDays); err != nil {
		return batch, errors.New("roast_finish_rejected", err.Error(), errors.ErrRule)
	}
	batch = s.Repo.Save(batch)
	s.Audits.Record(id, "roast_finished", actor, before, batch.Status, "roastcraft-1", map[string]string{"weight_loss": fmt.Sprintf("%.2f", batch.WeightLoss())})
	return batch, nil
}

func (s BatchService) MoveToCupping(id, actor string) (domain.RoastBatch, error) {
	batch, err := s.Repo.Get(id)
	if err != nil {
		return batch, err
	}
	before := batch.Status
	if err := batch.MoveToCupping(s.now()); err != nil {
		return batch, errors.New("rest_not_finished", err.Error(), errors.ErrRule)
	}
	batch = s.Repo.Save(batch)
	s.Audits.Record(id, "cupping_opened", actor, before, batch.Status, "roastcraft-1", nil)
	return batch, nil
}

func (s BatchService) ApplyDecision(id string, status domain.BatchStatus, actor string) (domain.RoastBatch, error) {
	batch, err := s.Repo.Get(id)
	if err != nil {
		return batch, err
	}
	before := batch.Status
	if err := batch.ApplyDecision(status, s.now()); err != nil {
		return batch, errors.New("decision_rejected", err.Error(), errors.ErrRule)
	}
	batch = s.Repo.Save(batch)
	s.Audits.Record(id, "quality_decision", actor, before, batch.Status, "roastcraft-1", map[string]string{"decision": string(status)})
	return batch, nil
}

func (s BatchService) Archive(id, actor string) (domain.RoastBatch, error) {
	batch, err := s.Repo.Get(id)
	if err != nil {
		return batch, err
	}
	before := batch.Status
	if err := batch.Archive(s.now()); err != nil {
		return batch, errors.New("archive_rejected", err.Error(), errors.ErrRule)
	}
	batch = s.Repo.Save(batch)
	s.Audits.Record(id, "batch_archived", actor, before, batch.Status, "roastcraft-1", nil)
	return batch, nil
}

func (s BatchService) Summary(id string) (map[string]any, error) {
	batch, err := s.Repo.Get(id)
	if err != nil {
		return nil, err
	}
	now := s.now()
	return map[string]any{
		"id":                batch.ID,
		"name":              batch.Name,
		"status":            batch.Status,
		"status_label":      domain.StatusLabel(batch.Status),
		"roast_level_label": domain.RoastLevelLabel(batch.RoastLevel),
		"progress":          batch.Progress(now),
		"weight_loss":       batch.WeightLoss(),
		"rest_hours":        batch.RestHours(now),
		"can_cup":           batch.CanCup(now),
		"next_actions":      batch.NextActions(now),
		"has_output_weight": batch.HasOutputWeight(),
		"version":           batch.Version,
		"lifecycle":         batch.Lifecycle(now),
		"created_date":      clock.New().DateLabel(batch.CreatedAt),
		"input_share":       batch.InputWeight.PercentageOf(batch.PlannedWeight),
	}, nil
}

func (s BatchService) Timeline(id string) ([]map[string]any, error) {
	if _, err := s.Repo.Get(id); err != nil {
		return nil, err
	}
	return s.Repo.Timeline(id), nil
}

func (s BatchService) AddNote(id, note, actor string) (domain.RoastBatch, error) {
	batch, err := s.Repo.Get(id)
	if err != nil {
		return batch, err
	}
	before := batch.Status
	if err := batch.AddNote(note, s.now()); err != nil {
		return batch, errors.New("note_rejected", err.Error(), errors.ErrInvalid)
	}
	batch = s.Repo.Save(batch)
	s.Audits.Record(id, "batch_note_added", actor, before, batch.Status, "roastcraft-1", map[string]string{"note_length": fmt.Sprint(len(note))})
	return batch, nil
}

func (s BatchService) Rename(id, name, actor string) (domain.RoastBatch, error) {
	batch, err := s.Repo.Get(id)
	if err != nil {
		return batch, err
	}
	before := batch.Status
	if err := batch.Rename(name, s.now()); err != nil {
		return batch, errors.New("rename_rejected", err.Error(), errors.ErrRule)
	}
	batch = s.Repo.Save(batch)
	s.Audits.Record(id, "batch_renamed", actor, before, batch.Status, "roastcraft-1", map[string]string{"name": batch.Name})
	return batch, nil
}

func (s BatchService) CompareWeights(id string) (map[string]any, error) {
	batch, err := s.Repo.Get(id)
	if err != nil {
		return nil, err
	}
	loss := batch.WeightLoss()
	remaining := float64(batch.InputWeight - batch.OutputWeight)
	return map[string]any{
		"input_weight":   batch.InputWeight,
		"output_weight":  batch.OutputWeight,
		"loss_weight":    remaining,
		"loss_percent":   loss,
		"planned_weight": batch.PlannedWeight,
		"planned_delta":  float64(batch.OutputWeight - batch.PlannedWeight),
		"has_output":     batch.HasOutputWeight(),
	}, nil
}

func (s BatchService) ReleaseChecklist(id string) (map[string]any, error) {
	batch, err := s.Repo.Get(id)
	if err != nil {
		return nil, err
	}
	now := s.now()
	return map[string]any{
		"batch_id":     id,
		"status":       batch.Status,
		"status_label": domain.StatusLabel(batch.Status),
		"progress":     batch.Progress(now),
		"rest":         batch.Rest.Summary(now),
		"risk_flags":   batch.RiskFlags(now),
		"next_actions": batch.NextActions(now),
		"metadata":     batch.Metadata(),
	}, nil
}
