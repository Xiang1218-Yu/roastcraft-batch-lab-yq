package service

import (
	"fmt"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/pkg/errors"
	"roastcraft-batch-lab-yq/pkg/ids"
)

type RoastService struct {
	Batches *repository.BatchRepository
	Repo    *repository.RoastRepository
	Audits  *AuditService
	Now     func() time.Time
}

func (s RoastService) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now().UTC()
}

func (s RoastService) AddCheckpoint(batchID, stage string, seconds int, temperature float64, rate float64, weight float64, note, actor string) (domain.RoastProcess, error) {
	batch, err := s.Batches.Get(batchID)
	if err != nil {
		return domain.RoastProcess{}, err
	}
	if batch.Status != domain.StatusRoasting {
		return domain.RoastProcess{}, errors.New("batch_not_roasting", "只有烘焙中的批次可以记录节点", errors.ErrRule)
	}
	process, _ := s.Repo.GetProcess(batchID)
	checkpoint := domain.RoastCheckpoint{
		ID: ids.New("checkpoint"), BatchID: batchID, Stage: domain.CheckpointStage(stage),
		Seconds: seconds, BeanTemp: domain.Temperature(temperature), Rate: rate,
		Weight: domain.Weight(weight), Note: note, CreatedBy: actor, CreatedAt: s.now(),
	}
	if err := process.Add(checkpoint); err != nil {
		return process, errors.New("checkpoint_rejected", err.Error(), errors.ErrRule)
	}
	process = s.Repo.SaveProcess(process)
	s.Audits.Record(batchID, "checkpoint_added", actor, batch.Status, batch.Status, "roastcraft-1", map[string]string{"stage": stage, "complete": fmt.Sprint(process.Complete)})
	return process, nil
}

func (s RoastService) GetProcess(batchID string) (domain.RoastProcess, error) {
	if _, err := s.Batches.Get(batchID); err != nil {
		return domain.RoastProcess{}, err
	}
	return s.Repo.GetProcess(batchID)
}

func (s RoastService) Preflight(batchID string) map[string]any {
	process, err := s.Repo.GetProcess(batchID)
	if err != nil {
		return map[string]any{"ok": false, "error": err.Error()}
	}
	return map[string]any{
		"complete":         process.CompleteEnough(),
		"checkpoint_count": len(process.Checkpoints),
		"has_charge":       process.HasStage(domain.StageCharge),
		"has_yellow":       process.HasStage(domain.StageYellow),
		"has_first_crack":  process.HasStage(domain.StageFirstCrack),
		"has_drop":         process.HasStage(domain.StageDrop),
	}
}

func (s RoastService) ProcessSummary(batchID string) (map[string]any, error) {
	process, err := s.Repo.RequireProcess(batchID)
	if err != nil {
		return nil, err
	}
	stages := s.Repo.Stages(batchID)
	temperatures := s.Repo.TemperatureRange(batchID)
	return map[string]any{
		"batch_id":          batchID,
		"complete":          process.CompleteEnough(),
		"stages":            stages,
		"duration_seconds":  s.Repo.Duration(batchID),
		"temperature_range": temperatures,
		"checkpoint_count":  s.Repo.CheckpointCount(batchID),
		"fresh":             s.Repo.Fresh(batchID, s.now()),
		"missing":           missingStages(process),
	}, nil
}

func (s RoastService) ValidateSequence(batchID string) (bool, []string) {
	process, err := s.Repo.GetProcess(batchID)
	if err != nil {
		return false, []string{err.Error()}
	}
	order := map[domain.CheckpointStage]int{
		domain.StageCharge: 1, domain.StageYellow: 2,
		domain.StageFirstCrack: 3, domain.StageDrop: 4,
	}
	reasons := make([]string, 0)
	last := 0
	for _, checkpoint := range process.Checkpoints {
		current := order[checkpoint.Stage]
		if current <= last {
			reasons = append(reasons, "关键节点顺序不符合烘焙过程")
		}
		if checkpoint.Seconds < 0 {
			reasons = append(reasons, "节点时间不能为负数")
		}
		last = current
	}
	return len(reasons) == 0, reasons
}

func (s RoastService) SequenceSummary(batchID string) []string {
	process, _ := s.Repo.GetProcess(batchID)
	result := make([]string, 0, len(process.SequenceStages()))
	for _, stage := range process.SequenceStages() {
		result = append(result, string(stage))
	}
	return result
}

func missingStages(process domain.RoastProcess) []string {
	result := make([]string, 0)
	for _, stage := range []domain.CheckpointStage{domain.StageCharge, domain.StageYellow, domain.StageFirstCrack, domain.StageDrop} {
		if !process.HasStage(stage) {
			result = append(result, string(stage))
		}
	}
	return result
}

func (s RoastService) BatchReport(batchID string) (map[string]any, error) {
	process, err := s.Repo.RequireProcess(batchID)
	if err != nil {
		return nil, err
	}
	ok, sequenceReasons := s.ValidateSequence(batchID)
	report := process.Report()
	report["sequence_ok"] = ok
	report["sequence_reasons"] = sequenceReasons
	report["preflight"] = s.Preflight(batchID)
	report["checkpoint_stages"] = s.Repo.Stages(batchID)
	return report, nil
}

func (s RoastService) StageReport(batchID string) (map[string]any, error) {
	process, err := s.Repo.RequireProcess(batchID)
	if err != nil {
		return nil, err
	}
	durations := process.StageDurations()
	total := 0
	for _, value := range durations {
		total += value
	}
	percentages := map[string]float64{}
	for stage, value := range durations {
		if total > 0 {
			percentages[stage] = float64(value) / float64(total)
		}
	}
	return map[string]any{"durations": durations, "percentages": percentages, "total_interval_seconds": total, "quality_flags": process.QualityFlags()}, nil
}
