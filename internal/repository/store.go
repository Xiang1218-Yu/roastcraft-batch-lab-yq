package repository

import (
	"sync"

	"roastcraft-batch-lab-yq/internal/domain"
)

type Store struct {
	mu            sync.RWMutex
	Batches       map[string]domain.RoastBatch
	Processes     map[string]domain.RoastProcess
	Profiles      map[string]domain.ProfileVersion
	Cuppings      map[string]domain.CuppingSession
	Decisions     map[string]domain.QualityDecision
	Audits        []domain.AuditEntry
	Notifications map[string]domain.Notification
}

func NewStore() *Store {
	return &Store{
		Batches:       map[string]domain.RoastBatch{},
		Processes:     map[string]domain.RoastProcess{},
		Profiles:      map[string]domain.ProfileVersion{},
		Cuppings:      map[string]domain.CuppingSession{},
		Decisions:     map[string]domain.QualityDecision{},
		Notifications: map[string]domain.Notification{},
	}
}

func (s *Store) Lock() func() {
	s.mu.Lock()
	return s.mu.Unlock
}

func (s *Store) Read() func() {
	s.mu.RLock()
	return s.mu.RUnlock
}

func (s *Store) Snapshot() map[string]any {
	unlock := s.Read()
	defer unlock()
	return map[string]any{
		"batches": s.Batches, "processes": s.Processes, "profiles": s.Profiles,
		"cuppings": s.Cuppings, "decisions": s.Decisions, "audits": s.Audits,
		"notifications": s.Notifications,
	}
}

func (s *Store) Counts() map[string]int {
	unlock := s.Read()
	defer unlock()
	return map[string]int{
		"batches":       len(s.Batches),
		"processes":     len(s.Processes),
		"profiles":      len(s.Profiles),
		"cuppings":      len(s.Cuppings),
		"decisions":     len(s.Decisions),
		"audits":        len(s.Audits),
		"notifications": len(s.Notifications),
	}
}

func (s *Store) Validate() []string {
	unlock := s.Read()
	defer unlock()
	issues := make([]string, 0)
	for id, batch := range s.Batches {
		if err := batch.Validate(); err != nil {
			issues = append(issues, id+": "+err.Error())
		}
		if process, ok := s.Processes[id]; ok && process.BatchID != id {
			issues = append(issues, id+": process batch mismatch")
		}
	}
	for id, process := range s.Processes {
		if process.BatchID == "" || id == "" {
			issues = append(issues, id+": process identity missing")
		}
	}
	for id, profile := range s.Profiles {
		if err := profile.Valid(); err != nil {
			issues = append(issues, id+": "+err.Error())
		}
	}
	return issues
}

func (s *Store) HasBatch(id string) bool {
	unlock := s.Read()
	defer unlock()
	_, ok := s.Batches[id]
	return ok
}
