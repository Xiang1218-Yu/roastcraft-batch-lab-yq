package domain

import (
	"fmt"
	"strings"
	"time"
)

type BatchStatus string

const (
	StatusPlanned  BatchStatus = "planned"
	StatusRoasting BatchStatus = "roasting"
	StatusResting  BatchStatus = "resting"
	StatusCupping  BatchStatus = "cupping"
	StatusReview   BatchStatus = "review"
	StatusApproved BatchStatus = "approved"
	StatusRework   BatchStatus = "rework"
	StatusRetest   BatchStatus = "retest"
	StatusArchived BatchStatus = "archived"
)

type GreenBeanLot struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Origin      string    `json:"origin"`
	Process     string    `json:"process"`
	HarvestYear int       `json:"harvest_year"`
	Moisture    float64   `json:"moisture"`
	CreatedAt   time.Time `json:"created_at"`
}

type RoastBatch struct {
	ID            string       `json:"id"`
	Bean          GreenBeanLot `json:"bean"`
	Name          string       `json:"name"`
	RoastLevel    string       `json:"roast_level"`
	PlannedWeight Weight       `json:"planned_weight"`
	InputWeight   Weight       `json:"input_weight"`
	OutputWeight  Weight       `json:"output_weight"`
	Status        BatchStatus  `json:"status"`
	Rest          RestWindow   `json:"rest"`
	ProfileID     string       `json:"profile_id"`
	Notes         string       `json:"notes"`
	CreatedBy     string       `json:"created_by"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
	Version       int          `json:"version"`
}

func AllBatchStatuses() []BatchStatus {
	return []BatchStatus{StatusPlanned, StatusRoasting, StatusResting, StatusCupping, StatusReview, StatusApproved, StatusRework, StatusRetest, StatusArchived}
}

func IsReviewQueueStatus(status BatchStatus) bool {
	return status == StatusRetest || status == StatusRework || status == StatusReview
}

func StatusLabel(status BatchStatus) string {
	labels := map[BatchStatus]string{
		StatusPlanned: "计划中", StatusRoasting: "烘焙中", StatusResting: "休息期",
		StatusCupping: "杯测中", StatusReview: "待复核", StatusApproved: "已合格",
		StatusRework: "返工", StatusRetest: "待复测", StatusArchived: "已封存",
	}
	if label, ok := labels[status]; ok {
		return label
	}
	return string(status)
}

func RoastLevelLabel(level string) string {
	return map[string]string{"light": "浅烘", "medium": "中烘", "dark": "深烘"}[level]
}

func ValidRoastLevel(level string) bool {
	return level == "light" || level == "medium" || level == "dark"
}

func (b RoastBatch) WeightLoss() float64 {
	return b.InputWeight.LossFrom(b.OutputWeight)
}

func (b RoastBatch) HasOutputWeight() bool {
	return b.OutputWeight.Valid() && b.OutputWeight < b.InputWeight
}

func (b RoastBatch) RestHours(now time.Time) float64 {
	if b.Rest.EndsAt.IsZero() {
		return 0
	}
	remaining := b.Rest.EndsAt.Sub(now).Hours()
	if remaining < 0 {
		return 0
	}
	return remaining
}

func (b RoastBatch) Progress(now time.Time) int {
	switch b.Status {
	case StatusPlanned:
		return 10
	case StatusRoasting:
		return 30
	case StatusResting:
		if b.Rest.Ready(now) {
			return 50
		}
		return 40
	case StatusCupping:
		return 65
	case StatusReview:
		return 80
	case StatusApproved, StatusRework, StatusRetest:
		return 95
	case StatusArchived:
		return 100
	default:
		return 0
	}
}

func (b RoastBatch) NextActions(now time.Time) []string {
	switch b.Status {
	case StatusPlanned:
		return []string{"开始烘焙", "确认当前曲线版本"}
	case StatusRoasting:
		return []string{"记录关键节点", "完成出豆并进入休息期"}
	case StatusResting:
		if b.Rest.Ready(now) {
			return []string{"创建杯测场次", "邀请第二位杯测员"}
		}
		return []string{"等待休息期结束"}
	case StatusCupping:
		return []string{"补齐两名杯测员意见", "运行质量预检"}
	case StatusReview, StatusRetest:
		return []string{"查看缺陷和规则原因", "补充杯测或复测证据"}
	case StatusRework:
		return []string{"创建下一版烘焙曲线", "记录返工说明"}
	case StatusApproved:
		return []string{"封存批次", "复制曲线创建下一次试烘"}
	case StatusArchived:
		return []string{"查看审计链", "导出批次证据"}
	default:
		return []string{"查看批次"}
	}
}

func (b RoastBatch) SearchText() string {
	return strings.Join([]string{b.ID, b.Name, b.Bean.Name, b.Bean.Origin, b.Bean.Process, string(b.Status), b.RoastLevel, b.Notes}, " ")
}

func (b RoastBatch) Validate() error {
	if b.ID == "" || b.Name == "" || b.Bean.Origin == "" {
		return fmt.Errorf("batch identity and bean origin are required")
	}
	if !ValidRoastLevel(b.RoastLevel) {
		return fmt.Errorf("unsupported roast level")
	}
	if !b.InputWeight.Valid() || (b.HasOutputWeight() && b.OutputWeight >= b.InputWeight) {
		return fmt.Errorf("batch weights are invalid")
	}
	if b.Status == StatusResting && b.Rest.EndsAt.Before(b.Rest.StartedAt) {
		return fmt.Errorf("rest window ends before it starts")
	}
	return nil
}

func (b RoastBatch) CanCup(now time.Time) bool {
	return b.Status == StatusResting && b.Rest.Ready(now)
}

func (b *RoastBatch) StartRoast(now time.Time) error {
	if b.Status != StatusPlanned {
		return fmt.Errorf("batch can start roasting only from planned")
	}
	b.Status = StatusRoasting
	b.UpdatedAt = now
	b.Version++
	return nil
}

func (b *RoastBatch) FinishRoast(now time.Time, output Weight, restDays int) error {
	if b.Status != StatusRoasting {
		return fmt.Errorf("batch can finish roasting only from roasting")
	}
	if !output.Valid() || output >= b.InputWeight {
		return fmt.Errorf("output weight must be positive and lower than input")
	}
	if restDays < 1 || restDays > 30 {
		return fmt.Errorf("rest days must be between 1 and 30")
	}
	b.OutputWeight = output
	b.Rest = RestWindow{StartedAt: now, EndsAt: now.Add(time.Duration(restDays) * 24 * time.Hour)}
	b.Status = StatusResting
	b.UpdatedAt = now
	b.Version++
	return nil
}

func (b *RoastBatch) MoveToCupping(now time.Time) error {
	if !b.CanCup(now) {
		return fmt.Errorf("rest window has not ended")
	}
	b.Status = StatusCupping
	b.UpdatedAt = now
	b.Version++
	return nil
}

func (b *RoastBatch) ApplyDecision(status BatchStatus, now time.Time) error {
	if b.Status != StatusCupping && b.Status != StatusReview && b.Status != StatusRetest {
		return fmt.Errorf("batch is not ready for a quality decision")
	}
	if status != StatusApproved && status != StatusRework && status != StatusRetest {
		return fmt.Errorf("unsupported quality decision")
	}
	b.Status = status
	b.UpdatedAt = now
	b.Version++
	return nil
}

func (b *RoastBatch) Archive(now time.Time) error {
	if b.Status != StatusApproved && b.Status != StatusRework {
		return fmt.Errorf("only approved or rework batches can be archived")
	}
	b.Status = StatusArchived
	b.UpdatedAt = now
	b.Version++
	return nil
}

func (b *RoastBatch) Rename(name string, now time.Time) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("batch name cannot be empty")
	}
	if b.Status == StatusArchived {
		return fmt.Errorf("archived batch cannot be renamed")
	}
	b.Name = name
	b.UpdatedAt = now
	b.Version++
	return nil
}

func (b *RoastBatch) AddNote(note string, now time.Time) error {
	note = strings.TrimSpace(note)
	if note == "" {
		return fmt.Errorf("note cannot be empty")
	}
	if b.Notes != "" {
		b.Notes += "\n"
	}
	b.Notes += now.Format("2006-01-02 15:04") + " " + note
	b.UpdatedAt = now
	b.Version++
	return nil
}

func (b RoastBatch) Lifecycle(now time.Time) []map[string]any {
	stages := AllBatchStatuses()[:6]
	result := make([]map[string]any, 0, len(stages))
	currentIndex := 0
	for index, stage := range stages {
		if stage == b.Status {
			currentIndex = index
		}
	}
	for index, stage := range stages {
		state := "pending"
		if index < currentIndex {
			state = "complete"
		}
		if index == currentIndex {
			state = "current"
		}
		result = append(result, map[string]any{
			"status":   stage,
			"label":    StatusLabel(stage),
			"state":    state,
			"progress": lifecycleProgress(index, len(stages)),
			"actions":  batchStageActions(stage, b, now),
		})
	}
	return result
}

func lifecycleProgress(index, total int) int {
	if total <= 1 {
		return 100
	}
	return int(float64(index) / float64(total-1) * 100)
}

func batchStageActions(stage BatchStatus, batch RoastBatch, now time.Time) []string {
	switch stage {
	case StatusPlanned:
		return []string{"确认生豆", "选择曲线", "开始烘焙"}
	case StatusRoasting:
		return []string{"记录投豆", "记录转黄", "记录一爆", "记录出豆"}
	case StatusResting:
		if batch.Rest.Ready(now) {
			return []string{"创建正式杯测"}
		}
		return []string{"等待休息期"}
	case StatusCupping:
		return []string{"提交两份杯测", "检查风味词"}
	case StatusReview:
		return []string{"查看质量原因", "确认复测方案"}
	case StatusApproved:
		return []string{"封存批次", "复制曲线"}
	default:
		return []string{"查看状态"}
	}
}

func (b RoastBatch) RiskFlags(now time.Time) []string {
	flags := make([]string, 0)
	if !ValidRoastLevel(b.RoastLevel) {
		flags = append(flags, "未知烘焙度")
	}
	if b.Status == StatusRoasting && now.Sub(b.UpdatedAt) > 2*time.Hour {
		flags = append(flags, "烘焙状态长时间未更新")
	}
	if b.Status == StatusResting && b.Rest.Ready(now) {
		flags = append(flags, "休息期已结束但尚未杯测")
	}
	if b.Status == StatusRetest {
		flags = append(flags, "质量结果等待复测")
	}
	if b.Status == StatusRework {
		flags = append(flags, "质量结果需要返工")
	}
	return flags
}

func (b RoastBatch) IsStale(now time.Time, threshold time.Duration) bool {
	if threshold <= 0 {
		threshold = 72 * time.Hour
	}
	return now.Sub(b.UpdatedAt) > threshold && b.Status != StatusArchived
}

func (b RoastBatch) Metadata() map[string]string {
	return map[string]string{
		"batch_id":    b.ID,
		"bean_origin": b.Bean.Origin,
		"process":     b.Bean.Process,
		"roast_level": b.RoastLevel,
		"status":      string(b.Status),
		"created_by":  b.CreatedBy,
	}
}
