package http

import (
	"net/http"
	"runtime"
	"time"
)

func (h *Handlers) Health(writer http.ResponseWriter, request *http.Request) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	Write(writer, http.StatusOK, map[string]any{"status": "ok", "service": "roastcraft", "go": runtime.Version(), "time": time.Now().UTC()})
}

func (h *Handlers) MetricsEndpoint(writer http.ResponseWriter, request *http.Request) {
	if h.Metrics == nil {
		Write(writer, http.StatusOK, map[string]any{})
		return
	}
	if request.URL.Query().Get("raw") == "1" {
		Raw(writer, http.StatusOK, h.Metrics.Snapshot())
		return
	}
	Write(writer, http.StatusOK, h.Metrics.Snapshot())
}

func (h *Handlers) Diagnostics(writer http.ResponseWriter, request *http.Request) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	value := map[string]any{
		"service":         "roastcraft",
		"metrics_scope":   "http-endpoint",
		"routes":          RouteNames(),
		"metrics":         h.Metrics.Health(),
		"store_counts":    h.Exporter.Store.Counts(),
		"store_issues":    h.Exporter.Store.Validate(),
		"export_manifest": h.Exporter.Manifest(),
		"workspace":       h.WorkspaceSvc.Diagnostic(),
		"recent_audits":   len(h.Audit.Recent(24)),
	}
	value["endpoint_count"] = len(h.Metrics.EndpointReport())
	value["healthy"] = len(value["store_issues"].([]string)) == 0
	Write(writer, http.StatusOK, value)
}

func (h *Handlers) ExportSection(writer http.ResponseWriter, request *http.Request) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	name := request.URL.Query().Get("name")
	data, err := h.Exporter.SectionJSON(name)
	if err != nil {
		Error(writer, err)
		return
	}
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	_, _ = writer.Write(data)
}
