package api

const (
	BatchesPath     = "/v1/batches"
	BatchDetailPath = "/v1/batches/:id"
	RoastPath       = "/v1/batches/:id/roast-checkpoints"
	CuppingPath     = "/v1/batches/:id/cuppings"
	QualityPath     = "/v1/batches/:id/quality"
	ProfilesPath    = "/v1/profiles"
	ComparePath     = "/v1/profiles/compare"
	PublishPath     = "/v1/profiles/:id/publish"
	WorkspacePath   = "/v1/workspace"
	AuditPath       = "/v1/batches/:id/audit"
	HealthPath      = "/v1/health"
	MetricsPath     = "/v1/metrics"
	ExportPath      = "/v1/export.json"
)

func Paths() []string {
	return []string{BatchesPath, BatchDetailPath, RoastPath, CuppingPath, QualityPath, ProfilesPath, ComparePath, PublishPath, WorkspacePath, AuditPath, HealthPath, MetricsPath, ExportPath}
}
