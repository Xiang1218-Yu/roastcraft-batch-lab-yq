package http

import (
	"fmt"
	"net/http"

	"roastcraft-batch-lab-yq/api"
	"roastcraft-batch-lab-yq/internal/domain"
)

func (h *Handlers) QualityHTTP(writer http.ResponseWriter, request *http.Request, batchID string) {
	if MatchMethod(request, http.MethodGet) {
		switch request.URL.Query().Get("view") {
		case "review-queue":
			Write(writer, http.StatusOK, h.Review.Summary())
			return
		case "explanation":
			value, err := h.Quality.Explanation(batchID)
			if err != nil {
				Error(writer, err)
				return
			}
			Write(writer, http.StatusOK, value)
			return
		case "publishability":
			value, err := h.Quality.Publishability(batchID)
			if err != nil {
				Error(writer, err)
				return
			}
			Write(writer, http.StatusOK, value)
			return
		case "digest":
			value, err := h.Quality.DecisionDigest(batchID)
			if err != nil {
				Error(writer, err)
				return
			}
			Write(writer, http.StatusOK, value)
			return
		case "action":
			value, err := h.Quality.DecisionAction(batchID)
			if err != nil {
				Error(writer, err)
				return
			}
			Write(writer, http.StatusOK, map[string]string{"action": value})
			return
		case "status-label":
			value, err := h.Quality.DecisionStatusLabel(batchID)
			if err != nil {
				Error(writer, err)
				return
			}
			Write(writer, http.StatusOK, map[string]string{"label": value})
			return
		case "score-label":
			value, err := h.Quality.DecisionScoreLabel(batchID)
			if err != nil {
				Error(writer, err)
				return
			}
			Write(writer, http.StatusOK, map[string]string{"label": value})
			return
		case "severe-defect":
			value, err := h.Quality.HasSevereDefect(batchID)
			if err != nil {
				Error(writer, err)
				return
			}
			Write(writer, http.StatusOK, map[string]bool{"has_severe_defect": value})
			return
		}
		decision, err := h.Quality.Get(batchID)
		if err != nil {
			Error(writer, err)
			return
		}
		Write(writer, http.StatusOK, decision)
		return
	}
	if !MatchMethod(request, http.MethodPost) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var input api.DecisionRequest
	if err := Decode(request, &input); err != nil {
		Error(writer, err)
		return
	}
	if input.Status == "" {
		var decision domain.QualityDecision
		var err error
		if request.URL.Query().Get("mode") == "recheck" {
			decision, err = h.Quality.Recheck(batchID, actor(input.Actor))
		} else {
			decision, err = h.Quality.Evaluate(batchID, actor(input.Actor))
		}
		if err != nil {
			Error(writer, err)
			return
		}
		h.Metrics.Count("decision")
		Write(writer, http.StatusOK, decision)
		return
	}
	canResolve, reason := h.Review.CanResolve(batchID)
	if !canResolve {
		Error(writer, fmt.Errorf("review is not available: %s", reason))
		return
	}
	batch, err := h.Review.Resolve(batchID, domain.BatchStatus(input.Status), actor(input.Actor))
	if err != nil {
		Error(writer, err)
		return
	}
	Write(writer, http.StatusOK, batch)
}

func (h *Handlers) QualityReasons(writer http.ResponseWriter, request *http.Request) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	Write(writer, http.StatusOK, h.Quality.ReasonCatalog())
}
