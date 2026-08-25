package repository

import (
	"sort"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/pkg/errors"
)

type RoastRepository struct {
	Store *Store
}

func (r RoastRepository) SaveProcess(process domain.RoastProcess) domain.RoastProcess {
	unlock := r.Store.Lock()
	defer unlock()
	r.Store.Processes[process.BatchID] = process
	return process
}

func (r RoastRepository) GetProcess(batchID string) (domain.RoastProcess, error) {
	unlock := r.Store.Read()
	defer unlock()
	process, ok := r.Store.Processes[batchID]
	if !ok {
		return domain.RoastProcess{BatchID: batchID, Checkpoints: []domain.RoastCheckpoint{}}, nil
	}
	sort.Slice(process.Checkpoints, func(i, j int) bool { return process.Checkpoints[i].Seconds < process.Checkpoints[j].Seconds })
	return process, nil
}

func (r RoastRepository) RequiredStageCount(batchID string) int {
	process, _ := r.GetProcess(batchID)
	count := 0
	for _, stage := range []domain.CheckpointStage{domain.StageCharge, domain.StageYellow, domain.StageFirstCrack, domain.StageDrop} {
		if process.HasStage(stage) {
			count++
		}
	}
	return count
}

func (r RoastRepository) CheckpointCount(batchID string) int {
	process, err := r.GetProcess(batchID)
	if err != nil {
		return 0
	}
	return len(process.Checkpoints)
}

func (r RoastRepository) RequireProcess(batchID string) (domain.RoastProcess, error) {
	process, err := r.GetProcess(batchID)
	if err != nil {
		return process, err
	}
	if process.BatchID == "" {
		return process, errors.ErrNotFound
	}
	return process, nil
}

func (r RoastRepository) Stages(batchID string) []string {
	process, _ := r.GetProcess(batchID)
	result := make([]string, 0, len(process.Checkpoints))
	for _, checkpoint := range process.Checkpoints {
		result = append(result, string(checkpoint.Stage))
	}
	return result
}

func (r RoastRepository) TemperatureRange(batchID string) [2]float64 {
	process, _ := r.GetProcess(batchID)
	if len(process.Checkpoints) == 0 {
		return [2]float64{}
	}
	minimum, maximum := process.Checkpoints[0].BeanTemp, process.Checkpoints[0].BeanTemp
	for _, point := range process.Checkpoints[1:] {
		if point.BeanTemp < minimum {
			minimum = point.BeanTemp
		}
		if point.BeanTemp > maximum {
			maximum = point.BeanTemp
		}
	}
	return [2]float64{float64(minimum), float64(maximum)}
}

func (r RoastRepository) Duration(batchID string) int {
	process, _ := r.GetProcess(batchID)
	if len(process.Checkpoints) == 0 {
		return 0
	}
	return process.Checkpoints[len(process.Checkpoints)-1].Seconds
}

func (r RoastRepository) Fresh(batchID string, now time.Time) bool {
	process, _ := r.GetProcess(batchID)
	if len(process.Checkpoints) == 0 {
		return false
	}
	return now.Sub(process.Checkpoints[len(process.Checkpoints)-1].CreatedAt) < 24*time.Hour
}
