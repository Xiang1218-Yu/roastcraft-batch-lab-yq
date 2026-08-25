package http

import (
	"net/http"

	"roastcraft-batch-lab-yq/api"
)

func (h *Handlers) CuppingHTTP(writer http.ResponseWriter, request *http.Request, batchID string) {
	if MatchMethod(request, http.MethodGet) {
		if request.URL.Query().Get("view") == "summary" {
			value, err := h.Cupping.Summary(batchID)
			if err != nil {
				Error(writer, err)
				return
			}
			Write(writer, http.StatusOK, value)
			return
		}
		if request.URL.Query().Get("view") == "compare" {
			value, err := h.Cupping.CompareTasters(batchID)
			if err != nil {
				Error(writer, err)
				return
			}
			Write(writer, http.StatusOK, value)
			return
		}
		session, err := h.Cupping.Get(batchID)
		if err != nil {
			Error(writer, err)
			return
		}
		Write(writer, http.StatusOK, session)
		return
	}
	if !MatchMethod(request, http.MethodPost) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	h.SubmitCupping(writer, request, batchID)
}

func (h *Handlers) SubmitCupping(writer http.ResponseWriter, request *http.Request, batchID string) {
	var input api.CuppingRequest
	if err := Decode(request, &input); err != nil {
		Error(writer, err)
		return
	}
	session, err := h.Cupping.Submit(batchID, input.Taster, input.Score, input.Aromas, input.Defects, input.Notes, actor(input.Actor))
	if err != nil {
		Error(writer, err)
		return
	}
	Write(writer, http.StatusCreated, session)
}

func (h *Handlers) CuppingReady(writer http.ResponseWriter, request *http.Request, batchID string) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	summary, err := h.Cupping.Summary(batchID)
	if err != nil {
		Error(writer, err)
		return
	}
	Write(writer, http.StatusOK, map[string]any{"ready": summary["ready"], "tasters": summary["tasters"], "status": summary["status"]})
}
