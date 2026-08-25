package repository

import (
	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/pkg/errors"
	"sort"
)

type CuppingRepository struct {
	Store *Store
}

func (r CuppingRepository) Save(session domain.CuppingSession) domain.CuppingSession {
	unlock := r.Store.Lock()
	defer unlock()
	r.Store.Cuppings[session.ID] = session
	return session
}

func (r CuppingRepository) Get(id string) (domain.CuppingSession, error) {
	unlock := r.Store.Read()
	defer unlock()
	session, ok := r.Store.Cuppings[id]
	if !ok {
		return domain.CuppingSession{}, errors.ErrNotFound
	}
	return session, nil
}

func (r CuppingRepository) ForBatch(batchID string) (domain.CuppingSession, error) {
	unlock := r.Store.Read()
	defer unlock()
	for _, session := range r.Store.Cuppings {
		if session.BatchID == batchID {
			return session, nil
		}
	}
	return domain.CuppingSession{}, errors.ErrNotFound
}

func (r CuppingRepository) CountTasters(batchID string) int {
	session, err := r.ForBatch(batchID)
	if err != nil {
		return 0
	}
	return session.UniqueTasters()
}

func (r CuppingRepository) Submissions(batchID string) []domain.CuppingSubmission {
	session, err := r.ForBatch(batchID)
	if err != nil {
		return []domain.CuppingSubmission{}
	}
	result := append([]domain.CuppingSubmission(nil), session.Submissions...)
	sort.Slice(result, func(i, j int) bool { return result[i].SubmittedAt.Before(result[j].SubmittedAt) })
	return result
}

func (r CuppingRepository) Scores(batchID string) []float64 {
	submissions := r.Submissions(batchID)
	result := make([]float64, 0, len(submissions))
	for _, submission := range submissions {
		result = append(result, submission.Score.Total())
	}
	return result
}

func (r CuppingRepository) AromaFamilies(batchID string) map[string]int {
	session, err := r.ForBatch(batchID)
	if err != nil {
		return map[string]int{}
	}
	result := map[string]int{}
	for _, aroma := range session.AllAromas() {
		result[aroma]++
	}
	return result
}
