package http

import "net/http"

func (h *Handlers) AuditHTTP(writer http.ResponseWriter, request *http.Request, batchID string) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	Write(writer, http.StatusOK, h.Audit.ForBatch(batchID, request.URL.Query().Get("q")))
}

func (h *Handlers) AuditSummary(writer http.ResponseWriter, request *http.Request, batchID string) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	Write(writer, http.StatusOK, map[string]any{
		"batch":        h.Audit.BatchDigest(batchID),
		"status_field": h.Audit.BatchDigest(batchID)["current_status"],
		"actors":       h.Audit.ActorDigest(batchID),
		"actions":      h.Audit.ActionSummary(batchID),
	})
}
