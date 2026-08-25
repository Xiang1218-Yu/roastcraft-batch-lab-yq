package http

import (
	"net/http"

	"roastcraft-batch-lab-yq/api"
)

func (h *Handlers) RoastCheckpoint(writer http.ResponseWriter, request *http.Request, batchID string) {
	if MatchMethod(request, http.MethodGet) {
		if request.URL.Query().Get("view") == "summary" {
			value, err := h.Roast.ProcessSummary(batchID)
			if err != nil {
				Error(writer, err)
				return
			}
			Write(writer, http.StatusOK, value)
			return
		}
		if request.URL.Query().Get("view") == "report" {
			value, err := h.Roast.BatchReport(batchID)
			if err != nil {
				Error(writer, err)
				return
			}
			Write(writer, http.StatusOK, value)
			return
		}
		if request.URL.Query().Get("view") == "stages" {
			value, err := h.Roast.StageReport(batchID)
			if err != nil {
				Error(writer, err)
				return
			}
			Write(writer, http.StatusOK, value)
			return
		}
		process, err := h.Roast.GetProcess(batchID)
		if err != nil {
			Error(writer, err)
			return
		}
		Write(writer, http.StatusOK, process)
		return
	}
	if !MatchMethod(request, http.MethodPost) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var input api.CheckpointRequest
	if err := Decode(request, &input); err != nil {
		Error(writer, err)
		return
	}
	process, err := h.Roast.AddCheckpoint(batchID, input.Stage, input.Seconds, input.Temperature, input.Rate, input.Weight, input.Note, actor(input.Actor))
	if err != nil {
		Error(writer, err)
		return
	}
	Write(writer, http.StatusCreated, process)
}

func (h *Handlers) RoastValidation(writer http.ResponseWriter, request *http.Request, batchID string) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	ok, reasons := h.Roast.ValidateSequence(batchID)
	Write(writer, http.StatusOK, map[string]any{"ok": ok, "reasons": reasons, "required_stages": h.Roast.Preflight(batchID)})
}
