package persistence

import (
	"sync"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
)

type Journal struct {
	mu      sync.Mutex
	Entries []domain.AuditEntry
	Cursor  int
}

func NewJournal() *Journal {
	return &Journal{Entries: []domain.AuditEntry{}}
}

func (j *Journal) Append(entry domain.AuditEntry) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.Entries = append(j.Entries, entry)
}

func (j *Journal) Next(limit int) []domain.AuditEntry {
	j.mu.Lock()
	defer j.mu.Unlock()
	if limit <= 0 {
		limit = 20
	}
	end := j.Cursor + limit
	if end > len(j.Entries) {
		end = len(j.Entries)
	}
	result := append([]domain.AuditEntry(nil), j.Entries[j.Cursor:end]...)
	j.Cursor = end
	return result
}

func (j *Journal) Size() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	return len(j.Entries)
}

func (j *Journal) Remaining() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	return len(j.Entries) - j.Cursor
}

func (j *Journal) Peek(limit int) []domain.AuditEntry {
	j.mu.Lock()
	defer j.mu.Unlock()
	if limit <= 0 {
		limit = 20
	}
	end := j.Cursor + limit
	if end > len(j.Entries) {
		end = len(j.Entries)
	}
	return append([]domain.AuditEntry(nil), j.Entries[j.Cursor:end]...)
}

func (j *Journal) Reset() {
	j.mu.Lock()
	j.Cursor = 0
	j.mu.Unlock()
}

func (j *Journal) Summary() map[string]any {
	j.mu.Lock()
	defer j.mu.Unlock()
	latest := time.Time{}
	if len(j.Entries) > 0 {
		latest = j.Entries[len(j.Entries)-1].CreatedAt
	}
	return map[string]any{"entries": len(j.Entries), "cursor": j.Cursor, "remaining": len(j.Entries) - j.Cursor, "latest": latest}
}

func (j *Journal) AppendMany(entries []domain.AuditEntry) int {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.Entries = append(j.Entries, entries...)
	return len(entries)
}
