package http

import (
	"net/http"
	"strings"

	"roastcraft-batch-lab-yq/api"
	"roastcraft-batch-lab-yq/internal/observability"
	"roastcraft-batch-lab-yq/internal/persistence"
	"roastcraft-batch-lab-yq/internal/service"
)

type Handlers struct {
	Batch        service.BatchService
	Roast        service.RoastService
	Profile      service.ProfileService
	Cupping      service.CuppingService
	Quality      service.QualityService
	Review       service.ReviewService
	Audit        service.AuditService
	WorkspaceSvc service.WorkspaceService
	Exporter     persistence.Exporter
	Metrics      *observability.Metrics
}

func NewHandlers(batch service.BatchService, roast service.RoastService, profile service.ProfileService, cupping service.CuppingService, quality service.QualityService, review service.ReviewService, audit service.AuditService, workspace service.WorkspaceService, exporter persistence.Exporter, metrics *observability.Metrics) *Handlers {
	return &Handlers{Batch: batch, Roast: roast, Profile: profile, Cupping: cupping, Quality: quality, Review: review, Audit: audit, WorkspaceSvc: workspace, Exporter: exporter, Metrics: metrics}
}

func (h *Handlers) Router(static http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/health", h.Health)
	mux.HandleFunc("/v1/metrics", h.MetricsEndpoint)
	mux.HandleFunc("/v1/metrics/report", h.MetricsEndpoint)
	mux.HandleFunc("/v1/export.json", h.Export)
	mux.HandleFunc("/v1/export/section", h.ExportSection)
	mux.HandleFunc("/v1/batches", h.Batches)
	mux.HandleFunc("/v1/batches/", h.BatchResource)
	mux.HandleFunc("/v1/profiles", h.Profiles)
	mux.HandleFunc("/v1/profiles/compare", h.CompareProfiles)
	mux.HandleFunc("/v1/profiles/", h.ProfileResource)
	mux.HandleFunc("/v1/quality/reasons", h.QualityReasons)
	mux.HandleFunc("/v1/diagnostics", h.Diagnostics)
	mux.HandleFunc("/v1/workspace", h.Workspace)
	mux.Handle("/", static)
	middleware := NewMiddleware(h.Metrics)
	// Keep endpoint metrics attached to the HTTP boundary.
	return middleware.Wrap(mux)
}

func MatchMethod(request *http.Request, method string) bool {
	return strings.EqualFold(request.Method, method)
}

func RouteNames() []string {
	return append(api.Paths(), api.ContractNames()...)
}
