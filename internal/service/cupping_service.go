package service

import (
	"fmt"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
	"roastcraft-batch-lab-yq/internal/rules"
	"roastcraft-batch-lab-yq/pkg/coffee"
	"roastcraft-batch-lab-yq/pkg/errors"
	"roastcraft-batch-lab-yq/pkg/ids"
)

type CuppingService struct {
	Batches *repository.BatchRepository
	Repo    *repository.CuppingRepository
	Audits  *AuditService
	Rest    rules.RestWindowRule
	Gate    rules.CuppingGate
	Now     func() time.Time
}

func (s CuppingService) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now().UTC()
}

func (s CuppingService) Open(batchID, actor string) (domain.CuppingSession, error) {
	batch, err := s.Batches.Get(batchID)
	if err != nil {
		return domain.CuppingSession{}, err
	}
	if !s.Rest.Ready(batch, s.now()) {
		return domain.CuppingSession{}, errors.New("rest_not_ready", "休息期尚未结束，不能创建正式杯测场次", errors.ErrRule)
	}
	if batch.Status == domain.StatusResting {
		if err := batch.MoveToCupping(s.now()); err != nil {
			return domain.CuppingSession{}, errors.New("cupping_transition_failed", err.Error(), errors.ErrRule)
		}
		s.Batches.Save(batch)
	}
	session := domain.CuppingSession{ID: ids.New("cupping"), BatchID: batchID, Status: domain.CuppingOpen, Submissions: []domain.CuppingSubmission{}, CreatedAt: s.now(), UpdatedAt: s.now()}
	session = s.Repo.Save(session)
	s.Audits.Record(batchID, "cupping_session_opened", actor, domain.StatusResting, domain.StatusCupping, "roastcraft-1", nil)
	return session, nil
}

func (s CuppingService) Submit(batchID, taster string, score coffee.ScoreCard, aromas []string, defects []domain.DefectTag, notes, actor string) (domain.CuppingSession, error) {
	session, err := s.Repo.ForBatch(batchID)
	if err != nil {
		session, err = s.Open(batchID, actor)
		if err != nil {
			return session, err
		}
	}
	submission := domain.CuppingSubmission{
		ID: ids.New("cup"), SessionID: session.ID, Taster: taster, Score: score,
		Aromas: aromas, Defects: domain.NormalizeDefects(defects), Notes: notes, SubmittedAt: s.now(),
	}
	if err := session.AddSubmission(submission); err != nil {
		return session, errors.New("cupping_submission_rejected", err.Error(), errors.ErrRule)
	}
	session = s.Repo.Save(session)
	s.Audits.Record(batchID, "cupping_submitted", actor, domain.StatusCupping, domain.StatusCupping, "roastcraft-1", map[string]string{"taster": taster, "total": fmtScore(score)})
	return session, nil
}

func (s CuppingService) Get(batchID string) (domain.CuppingSession, error) {
	return s.Repo.ForBatch(batchID)
}

func (s CuppingService) Summary(batchID string) (map[string]any, error) {
	session, err := s.Repo.ForBatch(batchID)
	if err != nil {
		return nil, err
	}
	aromas := session.AllAromas()
	average := s.Gate.Average(session)
	cards := make([]coffee.ScoreCard, 0, len(session.Submissions))
	for _, submission := range session.Submissions {
		cards = append(cards, submission.Score)
	}
	return map[string]any{
		"batch_id":          batchID,
		"status":            session.Status,
		"ready":             session.ReadyForDecision(),
		"tasters":           session.UniqueTasters(),
		"taster_count":      s.Repo.CountTasters(batchID),
		"score_samples":     s.Repo.Scores(batchID),
		"average":           session.DimensionAverages(),
		"average_card":      average,
		"highest_dimension": coffee.HighestDimension(average),
		"lowest_dimension":  coffee.LowestDimension(average),
		"total_average":     session.TotalScore(),
		"spread":            coffee.Spread(cards),
		"aromas":            aromas,
		"aroma_profile":     coffee.WeightedProfile(aromas),
		"has_aroma_defect":  coffee.ContainsDefect(aromas),
		"aroma_catalog":     coffee.Merge(aromas, coffee.DefectWords(aromas)),
		"defects":           domain.DefectSummary(session.Defects()),
		"severe_defects":    session.SevereDefects(),
		"consensus":         s.Gate.Consensus(session),
	}, nil
}

func (s CuppingService) CompareTasters(batchID string) (map[string]any, error) {
	session, err := s.Repo.ForBatch(batchID)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"count": len(session.Submissions), "tasters": []string{}, "differences": map[string]float64{}}
	names := make([]string, 0, len(session.Submissions))
	for _, item := range session.Submissions {
		names = append(names, item.Taster)
	}
	if len(session.Submissions) >= 2 {
		left, right := session.Submissions[0].Score, session.Submissions[1].Score
		result["differences"] = map[string]float64{
			"aroma": left.Aroma - right.Aroma, "flavor": left.Flavor - right.Flavor,
			"acidity": left.Acidity - right.Acidity, "body": left.Body - right.Body,
			"aftertaste": left.Aftertaste - right.Aftertaste, "sweetness": left.Sweetness - right.Sweetness,
		}
	}
	result["tasters"] = names
	return result, nil
}

func fmtScore(score coffee.ScoreCard) string {
	return fmt.Sprintf("%.2f", score.Total())
}
