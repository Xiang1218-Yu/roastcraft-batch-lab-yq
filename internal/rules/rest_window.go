package rules

import (
	"fmt"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
)

type RestWindowRule struct {
	MinimumDays int
}

func (r RestWindowRule) Validate(days int) error {
	if days < r.MinimumDays || days > 30 {
		return fmt.Errorf("rest window must be between %d and 30 days", r.MinimumDays)
	}
	return nil
}

func (r RestWindowRule) Ready(batch domain.RoastBatch, now time.Time) bool {
	return batch.Status == domain.StatusResting && batch.Rest.Ready(now)
}

func (r RestWindowRule) Message(batch domain.RoastBatch, now time.Time) string {
	if r.Ready(batch, now) {
		return "休息期已结束，可以进入正式杯测"
	}
	return "休息期尚未结束，暂不能提交正式杯测"
}
