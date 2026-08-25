package http

import (
	"net/http"
	"strings"

	"roastcraft-batch-lab-yq/api"
	"roastcraft-batch-lab-yq/internal/domain"
)

func (h *Handlers) Batches(writer http.ResponseWriter, request *http.Request) {
	if MatchMethod(request, http.MethodGet) {
		Write(writer, http.StatusOK, h.Batch.List(request.URL.Query().Get("q")))
		return
	}
	if !MatchMethod(request, http.MethodPost) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	h.CreateBatch(writer, request)
}

func (h *Handlers) CreateBatch(writer http.ResponseWriter, request *http.Request) {
	var input api.CreateBatchRequest
	if err := Decode(request, &input); err != nil {
		Error(writer, err)
		return
	}
	batch, err := h.Batch.Create(input.Name, input.Origin, input.Process, input.RoastLevel, actor(input.Actor), domain.Weight(input.InputWeight), input.RestDays, input.ProfileID)
	if err != nil {
		Error(writer, err)
		return
	}
	h.Metrics.Count("batch")
	Write(writer, http.StatusCreated, batch)
}

func (h *Handlers) BatchResource(writer http.ResponseWriter, request *http.Request) {
	path := strings.TrimPrefix(request.URL.Path, "/v1/batches/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writer.WriteHeader(http.StatusNotFound)
		return
	}
	id := Segment(request.URL.Path, 2)
	if len(parts) == 1 && MatchMethod(request, http.MethodGet) {
		batch, err := h.Batch.Get(id)
		if err != nil {
			Error(writer, err)
			return
		}
		Write(writer, http.StatusOK, batch)
		return
	}
	switch {
	case len(parts) == 2 && parts[1] == "roast-checkpoints":
		h.RoastCheckpoint(writer, request, id)
	case len(parts) == 2 && parts[1] == "validation":
		h.RoastValidation(writer, request, id)
	case len(parts) == 2 && parts[1] == "cuppings":
		h.CuppingHTTP(writer, request, id)
	case len(parts) == 2 && parts[1] == "summary":
		h.BatchSummary(writer, request, id)
	case len(parts) == 2 && parts[1] == "checklist":
		h.BatchChecklist(writer, request, id)
	case len(parts) == 2 && parts[1] == "timeline":
		h.BatchTimeline(writer, request, id)
	case len(parts) == 2 && parts[1] == "weights":
		h.BatchWeights(writer, request, id)
	case len(parts) == 2 && parts[1] == "quality":
		h.QualityHTTP(writer, request, id)
	case len(parts) == 2 && parts[1] == "audit":
		if request.URL.Query().Get("view") == "summary" {
			h.AuditSummary(writer, request, id)
			return
		}
		h.AuditHTTP(writer, request, id)
	default:
		writer.WriteHeader(http.StatusNotFound)
	}
}

func (h *Handlers) BatchSummary(writer http.ResponseWriter, request *http.Request, id string) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	value, err := h.Batch.Summary(id)
	if err != nil {
		Error(writer, err)
		return
	}
	Write(writer, http.StatusOK, value)
}

func (h *Handlers) BatchTimeline(writer http.ResponseWriter, request *http.Request, id string) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	value, err := h.Batch.Timeline(id)
	if err != nil {
		Error(writer, err)
		return
	}
	Write(writer, http.StatusOK, value)
}

func (h *Handlers) BatchWeights(writer http.ResponseWriter, request *http.Request, id string) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	value, err := h.Batch.CompareWeights(id)
	if err != nil {
		Error(writer, err)
		return
	}
	Write(writer, http.StatusOK, value)
}

func (h *Handlers) BatchChecklist(writer http.ResponseWriter, request *http.Request, id string) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	value, err := h.Batch.ReleaseChecklist(id)
	if err != nil {
		Error(writer, err)
		return
	}
	Write(writer, http.StatusOK, value)
}

func actor(value string) string {
	if strings.TrimSpace(value) == "" {
		return "browser-user"
	}
	return value
}
