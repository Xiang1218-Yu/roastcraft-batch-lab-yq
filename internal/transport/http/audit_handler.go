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
	entries := h.Audit.ForBatch(batchID, "")
	lastTransition := ""
	if len(entries) > 0 {
		lastTransition = entries[len(entries)-1].TransitionLabel()
	}
	Write(writer, http.StatusOK, map[string]any{
		"batch":           h.Audit.BatchDigest(batchID),
		"last_transition": lastTransition,
		"actors":          h.Audit.ActorDigest(batchID),
		"actions":         h.Audit.ActionSummary(batchID),
	})
}
