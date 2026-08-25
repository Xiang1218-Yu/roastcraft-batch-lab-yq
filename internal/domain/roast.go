package domain

import (
	"fmt"
	"sort"
	"time"
)

type CheckpointStage string

const (
	StageCharge     CheckpointStage = "charge"
	StageYellow     CheckpointStage = "yellow"
	StageFirstCrack CheckpointStage = "first_crack"
	StageDrop       CheckpointStage = "drop"
)

type RoastCheckpoint struct {
	ID        string          `json:"id"`
	BatchID   string          `json:"batch_id"`
	Stage     CheckpointStage `json:"stage"`
	Seconds   int             `json:"seconds"`
	BeanTemp  Temperature     `json:"bean_temperature"`
	Rate      float64         `json:"rate_of_rise"`
	Weight    Weight          `json:"weight"`
	Note      string          `json:"note"`
	CreatedBy string          `json:"created_by"`
	CreatedAt time.Time       `json:"created_at"`
}

func (c RoastCheckpoint) Valid() error {
	if c.Seconds < 0 || c.Seconds > 3600 {
		return fmt.Errorf("checkpoint seconds are out of range")
	}
	if !c.BeanTemp.Valid() {
		return fmt.Errorf("checkpoint temperature is out of range")
	}
	if !c.Weight.Valid() {
		return fmt.Errorf("checkpoint weight is invalid")
	}
	return nil
}

type RoastProcess struct {
	BatchID     string            `json:"batch_id"`
	Checkpoints []RoastCheckpoint `json:"checkpoints"`
	Complete    bool              `json:"complete"`
}

func (p RoastProcess) HasStage(stage CheckpointStage) bool {
	for _, checkpoint := range p.Checkpoints {
		if checkpoint.Stage == stage {
			return true
		}
	}
	return false
}

func (p RoastProcess) CompleteEnough() bool {
	return p.HasStage(StageCharge) && p.HasStage(StageYellow) && p.HasStage(StageFirstCrack) && p.HasStage(StageDrop)
}

func (p *RoastProcess) Add(checkpoint RoastCheckpoint) error {
	if err := checkpoint.Valid(); err != nil {
		return err
	}
	if checkpoint.BatchID != p.BatchID {
		return fmt.Errorf("checkpoint batch mismatch")
	}
	for _, existing := range p.Checkpoints {
		if existing.Stage == checkpoint.Stage {
			return fmt.Errorf("checkpoint stage already exists")
		}
	}
	p.Checkpoints = append(p.Checkpoints, checkpoint)
	p.Complete = p.CompleteEnough()
	return nil
}

func (p RoastProcess) Ordered() []RoastCheckpoint {
	result := append([]RoastCheckpoint(nil), p.Checkpoints...)
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Seconds == result[j].Seconds {
			return result[i].CreatedAt.Before(result[j].CreatedAt)
		}
		return result[i].Seconds < result[j].Seconds
	})
	return result
}

func (p RoastProcess) SequenceStages() []CheckpointStage {
	ordered := p.Ordered()
	result := make([]CheckpointStage, 0, len(ordered))
	for _, checkpoint := range ordered {
		result = append(result, checkpoint.Stage)
	}
	return result
}

func (p RoastProcess) StageDurations() map[string]int {
	ordered := p.Ordered()
	result := map[string]int{}
	for index := 1; index < len(ordered); index++ {
		result[string(ordered[index].Stage)] = ordered[index].Seconds - ordered[index-1].Seconds
	}
	return result
}

func (p RoastProcess) TemperatureChanges() []float64 {
	ordered := p.Ordered()
	result := make([]float64, 0)
	for index := 1; index < len(ordered); index++ {
		result = append(result, float64(ordered[index].BeanTemp-ordered[index-1].BeanTemp))
	}
	return result
}

func (p RoastProcess) QualityFlags() []string {
	ordered := p.Ordered()
	flags := make([]string, 0)
	if len(ordered) == 0 {
		return append(flags, "没有任何烘焙节点")
	}
	if !p.HasStage(StageCharge) {
		flags = append(flags, "缺少投豆节点")
	}
	if !p.HasStage(StageYellow) {
		flags = append(flags, "缺少转黄节点")
	}
	if !p.HasStage(StageFirstCrack) {
		flags = append(flags, "缺少一爆节点")
	}
	if !p.HasStage(StageDrop) {
		flags = append(flags, "缺少出豆节点")
	}
	if len(ordered) > 1 && ordered[len(ordered)-1].Seconds <= ordered[0].Seconds {
		flags = append(flags, "节点时间没有递增")
	}
	for _, point := range ordered {
		if point.Rate < -10 || point.Rate > 30 {
			flags = append(flags, string(point.Stage)+" 的升温速率异常")
		}
	}
	return flags
}

func (p RoastProcess) Report() map[string]any {
	return map[string]any{
		"batch_id":            p.BatchID,
		"complete":            p.CompleteEnough(),
		"checkpoints":         len(p.Checkpoints),
		"stages":              p.StageDurations(),
		"temperature_changes": p.TemperatureChanges(),
		"flags":               p.QualityFlags(),
		"ordered":             p.Ordered(),
	}
}
