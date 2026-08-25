package worker

import (
	"time"

	"roastcraft-batch-lab-yq/internal/persistence"
	"roastcraft-batch-lab-yq/internal/repository"
)

type SnapshotJob struct {
	Snapshot persistence.Snapshot
	Store    *repository.Store
}

func (j SnapshotJob) Run() error {
	return j.Snapshot.Save(j.Store)
}

func (j SnapshotJob) Status() map[string]any {
	return j.Snapshot.Describe()
}

func (j SnapshotJob) Validate() map[string]any {
	err := j.Snapshot.Validate()
	return map[string]any{"valid": err == nil, "fresh": j.Snapshot.Fresh(10 * time.Minute), "size": j.Snapshot.Size(), "error": errorText(err)}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
