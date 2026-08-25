package persistence

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/internal/repository"
)

type Exporter struct {
	Store *repository.Store
}

func (e Exporter) JSON() ([]byte, error) {
	return json.MarshalIndent(e.Store.Snapshot(), "", "  ")
}

func (e Exporter) Batch(batchID string) ([]byte, error) {
	if !e.Store.HasBatch(batchID) {
		return nil, domain.RequireText("", "batch")
	}
	unlock := e.Store.Read()
	defer unlock()
	batch, ok := e.Store.Batches[batchID]
	if !ok {
		return nil, domain.RequireText("", "batch")
	}
	value := map[string]any{"batch": batch, "process": e.Store.Processes[batchID], "decision": e.Store.Decisions[batchID], "audits": e.Store.Audits}
	return json.MarshalIndent(value, "", "  ")
}

func (e Exporter) CSV(batchID string) string {
	unlock := e.Store.Read()
	defer unlock()
	batch := e.Store.Batches[batchID]
	rows := []string{"id,name,status,roast_level,weight_loss,input_weight,output_weight"}
	rows = append(rows, strings.Join([]string{
		csv(batch.ID), csv(batch.Name), csv(string(batch.Status)), csv(batch.RoastLevel),
		format(batch.WeightLoss()), format(float64(batch.InputWeight)), format(float64(batch.OutputWeight)),
	}, ","))
	return strings.Join(rows, "\n")
}

func format(value float64) string {
	return strconv.FormatFloat(value, 'f', 2, 64)
}

func csv(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}

func (e Exporter) BatchSummary(batchID string) (string, error) {
	data, err := e.Batch(batchID)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("roastcraft batch export\n%s", data), nil
}

func (e Exporter) Manifest() map[string]any {
	counts := e.Store.Counts()
	return map[string]any{
		"format":       "roastcraft-snapshot-v1",
		"resources":    counts,
		"generated_at": time.Now().UTC(),
		"sections":     []string{"batches", "processes", "profiles", "cuppings", "decisions", "audits", "notifications"},
	}
}

func (e Exporter) Section(name string) (any, bool) {
	unlock := e.Store.Read()
	defer unlock()
	switch name {
	case "batches":
		return e.Store.Batches, true
	case "processes":
		return e.Store.Processes, true
	case "profiles":
		return e.Store.Profiles, true
	case "cuppings":
		return e.Store.Cuppings, true
	case "decisions":
		return e.Store.Decisions, true
	case "audits":
		return e.Store.Audits, true
	case "notifications":
		return e.Store.Notifications, true
	default:
		return nil, false
	}
}

func (e Exporter) SectionJSON(name string) ([]byte, error) {
	value, ok := e.Section(name)
	if !ok {
		return nil, fmt.Errorf("unknown export section %s", name)
	}
	return json.MarshalIndent(value, "", "  ")
}
