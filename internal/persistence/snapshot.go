package persistence

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"roastcraft-batch-lab-yq/internal/repository"
)

type Snapshot struct {
	Path string
}

func (s Snapshot) Save(store *repository.Store) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(store.Snapshot(), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.Path, data, 0o644)
}

func (s Snapshot) Exists() bool {
	_, err := os.Stat(s.Path)
	return err == nil
}

func (s Snapshot) Describe() map[string]any {
	info, err := os.Stat(s.Path)
	if err != nil {
		return map[string]any{"exists": false, "path": s.Path}
	}
	return map[string]any{"exists": true, "path": s.Path, "bytes": info.Size(), "modified_at": info.ModTime()}
}

func (s Snapshot) Validate() error {
	if s.Path == "" {
		return fmt.Errorf("snapshot path is empty")
	}
	if !s.Exists() {
		return nil
	}
	data, err := os.ReadFile(s.Path)
	if err != nil {
		return err
	}
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("snapshot is not valid JSON: %w", err)
	}
	for _, key := range []string{"batches", "processes", "profiles", "cuppings", "decisions", "audits", "notifications"} {
		if _, ok := value[key]; !ok {
			return fmt.Errorf("snapshot missing %s", key)
		}
	}
	return nil
}

func (s Snapshot) Size() int64 {
	info, err := os.Stat(s.Path)
	if err != nil {
		return 0
	}
	return info.Size()
}

func (s Snapshot) Fresh(maxAge time.Duration) bool {
	info, err := os.Stat(s.Path)
	if err != nil {
		return false
	}
	if maxAge <= 0 {
		maxAge = 10 * time.Minute
	}
	return time.Since(info.ModTime()) <= maxAge
}
